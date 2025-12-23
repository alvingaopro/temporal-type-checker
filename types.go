package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// AnalysisResult contains all type errors found during analysis
type AnalysisResult struct {
	Errors   []TypeError
	Warnings []TypeWarning
}

// TypeError represents a type mismatch error in Temporal workflow calls
type TypeError struct {
	File     string // Source file path
	Line     int    // Line number
	Column   int    // Column number
	Pattern  string // "ExecuteActivity", "ExecuteLocalActivity", "ExecuteWorkflow"
	Message  string // Error message
	Expected string // Expected type
	Actual   string // Actual type
	Fix      string // Suggested fix
}

// TypeWarning represents a non-critical type issue
type TypeWarning struct {
	File    string
	Line    int
	Column  int
	Message string
}

// CallSite represents a Temporal workflow/activity call site with type information
type CallSite struct {
	File          string           // Source file path
	Line          int              // Line number
	Column        int              // Column position
	Pattern       string           // "ExecuteActivity", "ExecuteLocalActivity", etc.
	CallExpr      *ast.CallExpr    // The ExecuteActivity/ExecuteWorkflow call
	GetCallExpr   *ast.CallExpr    // The Get() call if present
	ActivityFunc  types.Object     // The activity/workflow function being called
	Arguments     []ast.Expr       // Argument expressions
	ArgumentTypes []types.Type     // Argument types
	ResultVarType types.Type       // Type of result variable from Get(&result)
	ContextArg    ast.Expr         // The context argument
	Fset          *token.FileSet   // File set for position info
	TypesInfo     *types.Info      // Type information from package
}

// HasGet returns true if this call site has a chained .Get() call
func (cs *CallSite) HasGet() bool {
	return cs.GetCallExpr != nil
}

// Position returns a string representation of the file position
func (cs *CallSite) Position() string {
	pos := cs.Fset.Position(cs.CallExpr.Pos())
	return pos.String()
}

// AddError adds a type error to the result
func (ar *AnalysisResult) AddError(err TypeError) {
	ar.Errors = append(ar.Errors, err)
}

// AddWarning adds a warning to the result
func (ar *AnalysisResult) AddWarning(warn TypeWarning) {
	ar.Warnings = append(ar.Warnings, warn)
}

// HasErrors returns true if there are any errors
func (ar *AnalysisResult) HasErrors() bool {
	return len(ar.Errors) > 0
}

// HasWarnings returns true if there are any warnings
func (ar *AnalysisResult) HasWarnings() bool {
	return len(ar.Warnings) > 0
}
