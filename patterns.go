package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// FindTemporalCalls finds all Temporal workflow/activity calls in a file
func FindTemporalCalls(file *ast.File, pkg *types.Package, info *types.Info, fset *token.FileSet) []*CallSite {
	var callSites []*CallSite

	ast.Inspect(file, func(n ast.Node) bool {
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		// Check if this is a .Get() call potentially chained from ExecuteActivity
		if callSite := tryExtractTemporalCall(callExpr, file, pkg, info, fset); callSite != nil {
			callSites = append(callSites, callSite)
		}

		return true
	})

	// Deduplicate call sites by position
	// When we have workflow.ExecuteActivity(...).Get(...), we might detect it twice
	// Keep the version with .Get() if there are duplicates at the same position
	return deduplicateCallSites(callSites)
}

// deduplicateCallSites removes duplicate call sites at the same position
func deduplicateCallSites(callSites []*CallSite) []*CallSite {
	type key struct {
		file   string
		line   int
		column int
	}

	seen := make(map[key]*CallSite)

	for _, cs := range callSites {
		k := key{cs.File, cs.Line, cs.Column}

		// If we've seen this position before, prefer the one with .Get()
		if existing, ok := seen[k]; ok {
			if cs.HasGet() && !existing.HasGet() {
				seen[k] = cs
			}
			// Otherwise keep the existing one
		} else {
			seen[k] = cs
		}
	}

	// Convert map back to slice
	result := make([]*CallSite, 0, len(seen))
	for _, cs := range seen {
		result = append(result, cs)
	}

	return result
}

// tryExtractTemporalCall attempts to extract a Temporal call from an expression
func tryExtractTemporalCall(expr *ast.CallExpr, file *ast.File, pkg *types.Package, info *types.Info, fset *token.FileSet) *CallSite {
	// Pattern 1: workflow.ExecuteActivity(...).Get(ctx, &result)
	// Pattern 2: workflow.ExecuteLocalActivity(...).Get(ctx, &result)
	// Pattern 3: workflow.ExecuteChildWorkflow(...).Get(ctx, &result)
	// Pattern 4: workflow.ExecuteActivity(...) without .Get()

	// Check if this is a .Get() call
	if isGetCall(expr) {
		// Extract the chained ExecuteActivity/ExecuteLocalActivity call
		if sel, ok := expr.Fun.(*ast.SelectorExpr); ok {
			if executeCall, ok := sel.X.(*ast.CallExpr); ok {
				// Only extract if the execute call is a Temporal pattern
				pattern := identifyTemporalPattern(executeCall)
				if pattern != "" {
					return extractCallSiteWithGet(executeCall, expr, file, pkg, info, fset)
				}
			}
		}
		// .Get() on non-Temporal call, skip
		return nil
	}

	// Check if this is a direct ExecuteActivity/ExecuteLocalActivity/ExecuteChildWorkflow call
	// But only if it's NOT part of a .Get() chain (to avoid duplicates)
	pattern := identifyTemporalPattern(expr)
	if pattern != "" {
		// Check if this call is the receiver of a .Get() call
		// We'll skip it here since it will be picked up by the .Get() case above
		// This is a simplification - in a real implementation we might need to track parent nodes
		return extractCallSiteWithoutGet(expr, pattern, file, pkg, info, fset)
	}

	return nil
}

// isGetCall checks if the call expression is a .Get() call
func isGetCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return sel.Sel.Name == "Get"
}

// identifyTemporalPattern identifies if this is a Temporal workflow call
func identifyTemporalPattern(call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}

	// Check for workflow.ExecuteActivity, workflow.ExecuteLocalActivity, etc.
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}

	if x.Name == "workflow" {
		switch sel.Sel.Name {
		case "ExecuteActivity":
			return "ExecuteActivity"
		case "ExecuteLocalActivity":
			return "ExecuteLocalActivity"
		case "ExecuteChildWorkflow":
			return "ExecuteChildWorkflow"
		}
	}

	return ""
}

// extractCallSiteWithGet extracts a call site with a chained .Get() call
func extractCallSiteWithGet(executeCall *ast.CallExpr, getCall *ast.CallExpr, file *ast.File, pkg *types.Package, info *types.Info, fset *token.FileSet) *CallSite {
	pattern := identifyTemporalPattern(executeCall)
	if pattern == "" {
		return nil
	}

	// Extract arguments (skip context which is first arg)
	var arguments []ast.Expr
	var argumentTypes []types.Type
	var activityFuncArg ast.Expr
	var contextArg ast.Expr

	if len(executeCall.Args) < 2 {
		// Need at least ctx and activity reference
		return nil
	}

	contextArg = executeCall.Args[0]
	activityFuncArg = executeCall.Args[1]

	// Remaining args are the activity arguments
	for i := 2; i < len(executeCall.Args); i++ {
		arg := executeCall.Args[i]
		arguments = append(arguments, arg)
		if t := info.TypeOf(arg); t != nil {
			argumentTypes = append(argumentTypes, t)
		}
	}

	// Extract activity function
	activityFunc := extractActivityFunction(activityFuncArg, info)

	// Extract result type from Get(&result)
	var resultVarType types.Type
	if len(getCall.Args) >= 2 {
		resultArg := getCall.Args[1]
		if t := info.TypeOf(resultArg); t != nil {
			// Unwrap pointer from &result
			if ptr, ok := t.(*types.Pointer); ok {
				resultVarType = ptr.Elem()
			}
		}
	}

	pos := fset.Position(executeCall.Pos())

	return &CallSite{
		File:          pos.Filename,
		Line:          pos.Line,
		Column:        pos.Column,
		Pattern:       pattern,
		CallExpr:      executeCall,
		GetCallExpr:   getCall,
		ActivityFunc:  activityFunc,
		Arguments:     arguments,
		ArgumentTypes: argumentTypes,
		ResultVarType: resultVarType,
		ContextArg:    contextArg,
		Fset:          fset,
		TypesInfo:     info,
	}
}

// extractCallSiteWithoutGet extracts a call site without .Get() (fire-and-forget)
func extractCallSiteWithoutGet(executeCall *ast.CallExpr, pattern string, file *ast.File, pkg *types.Package, info *types.Info, fset *token.FileSet) *CallSite {
	// Extract arguments
	var arguments []ast.Expr
	var argumentTypes []types.Type
	var activityFuncArg ast.Expr
	var contextArg ast.Expr

	if len(executeCall.Args) < 2 {
		return nil
	}

	contextArg = executeCall.Args[0]
	activityFuncArg = executeCall.Args[1]

	for i := 2; i < len(executeCall.Args); i++ {
		arg := executeCall.Args[i]
		arguments = append(arguments, arg)
		if t := info.TypeOf(arg); t != nil {
			argumentTypes = append(argumentTypes, t)
		}
	}

	activityFunc := extractActivityFunction(activityFuncArg, info)

	pos := fset.Position(executeCall.Pos())

	return &CallSite{
		File:          pos.Filename,
		Line:          pos.Line,
		Column:        pos.Column,
		Pattern:       pattern,
		CallExpr:      executeCall,
		GetCallExpr:   nil,
		ActivityFunc:  activityFunc,
		Arguments:     arguments,
		ArgumentTypes: argumentTypes,
		ResultVarType: nil,
		ContextArg:    contextArg,
		Fset:          fset,
		TypesInfo:     info,
	}
}

// extractActivityFunction extracts the activity function from the activity argument
func extractActivityFunction(activityArg ast.Expr, info *types.Info) types.Object {
	// Handle selector expressions like activities.SomeMethod
	if sel, ok := activityArg.(*ast.SelectorExpr); ok {
		// Get the type of the receiver (e.g., activities)
		if receiverType := info.TypeOf(sel.X); receiverType != nil {
			// Look up the method in the receiver's method set
			return lookupMethod(receiverType, sel.Sel.Name)
		}
	}

	// Handle direct function references
	if ident, ok := activityArg.(*ast.Ident); ok {
		return info.ObjectOf(ident)
	}

	// For other cases, try to get the object from type info
	if obj := info.ObjectOf(astToIdent(activityArg)); obj != nil {
		return obj
	}

	return nil
}

// lookupMethod looks up a method in a type's method set
func lookupMethod(t types.Type, methodName string) types.Object {
	// Get method set for the type (this handles both pointer and value receivers)
	methodSet := types.NewMethodSet(t)
	for i := 0; i < methodSet.Len(); i++ {
		method := methodSet.At(i)
		if method.Obj().Name() == methodName {
			return method.Obj()
		}
	}

	// Also try the pointer type if t is not already a pointer
	if _, ok := t.(*types.Pointer); !ok {
		ptrType := types.NewPointer(t)
		methodSet = types.NewMethodSet(ptrType)
		for i := 0; i < methodSet.Len(); i++ {
			method := methodSet.At(i)
			if method.Obj().Name() == methodName {
				return method.Obj()
			}
		}
	}

	return nil
}

// astToIdent attempts to extract an identifier from an expression
func astToIdent(expr ast.Expr) *ast.Ident {
	switch e := expr.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	default:
		return nil
	}
}
