package main

import (
	"fmt"
	"go/types"
	"strings"
)

// ValidateCallSite validates a Temporal call site and returns any type errors found
func ValidateCallSite(cs *CallSite, strict bool) []TypeError {
	var errors []TypeError

	// Skip if we couldn't resolve the activity function
	if cs.ActivityFunc == nil {
		// This might be a string-based activity reference, which we can't validate
		// Add warning for debugging
		return errors
	}

	// Get function signature
	funcType, ok := cs.ActivityFunc.Type().(*types.Signature)
	if !ok {
		return errors
	}

	// Validate context parameter
	if err := validateContextParameter(cs, funcType); err != nil {
		errors = append(errors, *err)
	}

	// Validate argument count and types
	errors = append(errors, validateArguments(cs, funcType, strict)...)

	// Validate result type if .Get() is present
	if cs.HasGet() && cs.ResultVarType != nil {
		if err := validateResultType(cs, funcType, strict); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}

// validateContextParameter validates that the context parameter is the correct type
func validateContextParameter(cs *CallSite, funcSig *types.Signature) *TypeError {
	if funcSig.Params().Len() == 0 {
		return nil
	}

	// Skip context validation for ExecuteActivity/ExecuteLocalActivity
	// The Temporal framework automatically converts workflow.Context to context.Context
	// when calling activities, so this check would produce false positives
	if cs.Pattern == "ExecuteActivity" || cs.Pattern == "ExecuteLocalActivity" {
		return nil
	}

	// Get the first parameter type
	firstParam := funcSig.Params().At(0)
	paramType := firstParam.Type()

	// Get the actual context argument type
	contextType := cs.TypesInfo.TypeOf(cs.ContextArg)
	if contextType == nil {
		return nil
	}

	// Check if parameter is context.Context or workflow.Context
	paramTypeName := types.TypeString(paramType, nil)
	contextTypeName := types.TypeString(contextType, nil)

	// For workflows (ExecuteChildWorkflow), check context matches
	if !types.Identical(paramType, contextType) {
		pos := cs.Fset.Position(cs.ContextArg.Pos())
		return &TypeError{
			File:     cs.File,
			Line:     pos.Line,
			Column:   pos.Column,
			Pattern:  cs.Pattern,
			Message:  "Context type mismatch",
			Expected: paramTypeName,
			Actual:   contextTypeName,
			Fix:      fmt.Sprintf("Expected %s but got %s", paramTypeName, contextTypeName),
		}
	}

	return nil
}

// validateArguments validates argument count and types
func validateArguments(cs *CallSite, funcSig *types.Signature, strict bool) []TypeError {
	var errors []TypeError

	// Get function parameters (skip context which is first)
	paramCount := funcSig.Params().Len()
	if paramCount == 0 {
		return errors
	}

	// Skip first parameter (context)
	expectedArgCount := paramCount - 1
	actualArgCount := len(cs.Arguments)

	// Check if function is variadic
	isVariadic := funcSig.Variadic()

	// Validate argument count
	if !isVariadic && actualArgCount != expectedArgCount {
		errors = append(errors, TypeError{
			File:    cs.File,
			Line:    cs.Line,
			Column:  cs.Column,
			Pattern: cs.Pattern,
			Message: fmt.Sprintf("Argument count mismatch: expected %d, got %d", expectedArgCount, actualArgCount),
			Fix:     fmt.Sprintf("Function %s expects %d arguments (excluding context)", cs.ActivityFunc.Name(), expectedArgCount),
		})
		return errors
	}

	if isVariadic && actualArgCount < expectedArgCount-1 {
		errors = append(errors, TypeError{
			File:    cs.File,
			Line:    cs.Line,
			Column:  cs.Column,
			Pattern: cs.Pattern,
			Message: fmt.Sprintf("Argument count mismatch: expected at least %d, got %d", expectedArgCount-1, actualArgCount),
			Fix:     fmt.Sprintf("Function %s is variadic and expects at least %d arguments", cs.ActivityFunc.Name(), expectedArgCount-1),
		})
		return errors
	}

	// Validate each argument type
	for i := 0; i < len(cs.Arguments) && i < expectedArgCount; i++ {
		// Get expected parameter type (i+1 because we skip context)
		expectedParam := funcSig.Params().At(i + 1)
		expectedType := expectedParam.Type()

		// Handle variadic parameters
		if isVariadic && i >= expectedArgCount-1 {
			// For variadic params, unwrap the slice type
			if slice, ok := expectedType.(*types.Slice); ok {
				expectedType = slice.Elem()
			}
		}

		// Get actual argument type
		actualType := cs.ArgumentTypes[i]

		// Compare types
		if match, message := compareTypes(expectedType, actualType, strict); !match {
			pos := cs.Fset.Position(cs.Arguments[i].Pos())

			fix := generateArgumentFix(expectedType, actualType, i+1)

			errors = append(errors, TypeError{
				File:     cs.File,
				Line:     pos.Line,
				Column:   pos.Column,
				Pattern:  cs.Pattern,
				Message:  fmt.Sprintf("Argument #%d type mismatch in %s", i+1, cs.ActivityFunc.Name()),
				Expected: types.TypeString(expectedType, nil),
				Actual:   types.TypeString(actualType, nil),
				Fix:      fix + "\n" + message,
			})
		}
	}

	return errors
}

// validateResultType validates that the .Get() result type matches the function return type
func validateResultType(cs *CallSite, funcSig *types.Signature, strict bool) *TypeError {
	// Get function return type (should be (T, error) or just error)
	results := funcSig.Results()
	if results.Len() == 0 {
		return nil
	}

	// Get the first return value (before error)
	var returnType types.Type
	if results.Len() == 1 {
		// Check if it's error
		if isErrorType(results.At(0).Type()) {
			// No result to validate
			return nil
		}
		returnType = results.At(0).Type()
	} else {
		// Multiple return values, first should be the result
		returnType = results.At(0).Type()
	}

	// Compare with result variable type
	if match, message := compareTypes(returnType, cs.ResultVarType, strict); !match {
		pos := cs.Fset.Position(cs.GetCallExpr.Args[1].Pos())

		fix := generateResultFix(returnType, cs.ResultVarType)

		return &TypeError{
			File:     cs.File,
			Line:     pos.Line,
			Column:   pos.Column,
			Pattern:  cs.Pattern,
			Message:  fmt.Sprintf("Result type mismatch in Get() for %s", cs.ActivityFunc.Name()),
			Expected: types.TypeString(returnType, nil),
			Actual:   types.TypeString(cs.ResultVarType, nil),
			Fix:      fix + "\n" + message,
		}
	}

	return nil
}

// compareTypes compares two types and returns whether they match and a detail message
// This function is Temporal-aware and allows certain conversions that Temporal handles via serialization
func compareTypes(expected, actual types.Type, strict bool) (bool, string) {
	// Direct match
	if types.Identical(expected, actual) {
		return true, ""
	}

	// Allow nil for pointer types, slices, maps, interfaces, channels, and functions
	// In Go, nil is a valid value for these types
	if isNilType(actual) && isNilCompatible(expected) {
		return true, ""
	}

	// Check pointer depth mismatch
	expectedDepth := pointerDepth(expected)
	actualDepth := pointerDepth(actual)

	// Unwrap pointers to compare base types
	expectedBase := unwrapPointers(expected)
	actualBase := unwrapPointers(actual)

	// If base types are identical, pointer depths must match exactly (in strict mode)
	if types.Identical(expectedBase, actualBase) {
		if expectedDepth != actualDepth {
			// In non-strict mode, allow one-level pointer depth differences
			// This is common in Temporal due to serialization/deserialization
			if !strict && abs(expectedDepth-actualDepth) == 1 {
				return true, ""
			}
			return false, fmt.Sprintf("Pointer depth mismatch: expected %d pointer level(s), got %d pointer level(s)", expectedDepth, actualDepth)
		}
		// Base types match and pointer depths match, but Identical returned false?
		// This shouldn't happen, but return true anyway
		return true, ""
	}

	// Temporal-aware: Check if this is a serialization-compatible conversion
	// Temporal serializes/deserializes arguments, so certain type conversions are allowed
	if isTemporalCompatible(expected, actual) {
		return true, ""
	}

	// Check if types are assignable (handles interfaces, etc.)
	// But be strict: don't allow assignability if there's a pointer depth difference
	if types.AssignableTo(actual, expected) {
		// Still check pointer depths even for assignable types
		if expectedDepth != actualDepth {
			return false, fmt.Sprintf("Pointer depth mismatch: expected %d pointer level(s), got %d pointer level(s)", expectedDepth, actualDepth)
		}
		return true, ""
	}

	// Type mismatch
	return false, fmt.Sprintf("Type mismatch: expected %s, got %s",
		types.TypeString(expected, nil),
		types.TypeString(actual, nil))
}

// isTemporalCompatible checks if two types are compatible via Temporal's serialization
// Temporal serializes arguments to JSON/protobuf, so certain type conversions work at runtime
func isTemporalCompatible(expected, actual types.Type) bool {
	// Case 1: []interface{} to []T
	// Temporal can deserialize []interface{} to any slice type
	actualSlice, actualIsSlice := actual.(*types.Slice)
	_, expectedIsSlice := expected.(*types.Slice)

	if actualIsSlice && expectedIsSlice {
		// Check if actual element is interface{} or empty interface
		actualElem := actualSlice.Elem()
		if isEmptyInterface(actualElem) {
			// []interface{} can be serialized to any []T
			return true
		}

		// Check if element types are compatible through serialization
		// e.g., []map[string]interface{} to []SomeStruct
		if isEmptyInterface(actualElem) || isMapStringInterface(actualElem) {
			return true
		}
	}

	// Case 2: interface{} to any type
	// Temporal can deserialize interface{} to any concrete type
	if isEmptyInterface(actual) {
		return true
	}

	// Case 3: map[string]interface{} to struct
	// Temporal can deserialize JSON objects to structs
	if isMapStringInterface(actual) {
		if _, ok := expected.Underlying().(*types.Struct); ok {
			return true
		}
	}

	return false
}

// isEmptyInterface checks if a type is the empty interface (interface{})
func isEmptyInterface(t types.Type) bool {
	iface, ok := t.(*types.Interface)
	if !ok {
		return false
	}
	// Empty interface has no methods
	return iface.NumMethods() == 0 && iface.NumEmbeddeds() == 0
}

// isMapStringInterface checks if a type is map[string]interface{}
func isMapStringInterface(t types.Type) bool {
	m, ok := t.(*types.Map)
	if !ok {
		return false
	}

	// Check if key is string
	if keyBasic, ok := m.Key().(*types.Basic); ok {
		if keyBasic.Kind() != types.String {
			return false
		}
	} else {
		return false
	}

	// Check if value is interface{}
	return isEmptyInterface(m.Elem())
}

// pointerDepth returns the number of pointer indirections in a type
func pointerDepth(t types.Type) int {
	depth := 0
	for {
		ptr, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		depth++
		t = ptr.Elem()
	}
	return depth
}

// unwrapPointers unwraps all pointer levels from a type
func unwrapPointers(t types.Type) types.Type {
	for {
		ptr, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		t = ptr.Elem()
	}
	return t
}

// isErrorType checks if a type is the error interface
func isErrorType(t types.Type) bool {
	return types.TypeString(t, nil) == "error"
}

// generateArgumentFix generates a suggested fix for argument type mismatches
func generateArgumentFix(expected, actual types.Type, argNum int) string {
	expectedDepth := pointerDepth(expected)
	actualDepth := pointerDepth(actual)

	if expectedDepth < actualDepth {
		diff := actualDepth - expectedDepth
		if diff == 1 {
			return fmt.Sprintf("Remove one '&' from argument #%d", argNum)
		}
		return fmt.Sprintf("Remove %d '&' operators from argument #%d", diff, argNum)
	}

	if expectedDepth > actualDepth {
		diff := expectedDepth - actualDepth
		if diff == 1 {
			return fmt.Sprintf("Add '&' to argument #%d", argNum)
		}
		return fmt.Sprintf("Add %d '&' operators to argument #%d", diff, argNum)
	}

	return fmt.Sprintf("Fix argument #%d type", argNum)
}

// generateResultFix generates a suggested fix for result type mismatches
func generateResultFix(expected, actual types.Type) string {
	expectedDepth := pointerDepth(expected)
	actualDepth := pointerDepth(actual)

	if expectedDepth < actualDepth {
		diff := actualDepth - expectedDepth
		if diff == 1 {
			return "Declare result variable with one less pointer level"
		}
		return fmt.Sprintf("Declare result variable with %d fewer pointer levels", diff)
	}

	if expectedDepth > actualDepth {
		diff := expectedDepth - actualDepth
		if diff == 1 {
			return "Declare result variable as pointer"
		}
		return fmt.Sprintf("Declare result variable with %d more pointer levels", diff)
	}

	return "Fix result variable type to match activity return type"
}

// typeShortName returns a shortened type name for display
func typeShortName(t types.Type) string {
	s := types.TypeString(t, func(p *types.Package) string {
		// Use package name instead of full path
		return p.Name()
	})

	// Shorten common long type names
	s = strings.ReplaceAll(s, "github.com/sugerio/marketplace-service/", "")

	return s
}

// abs returns the absolute value of an integer
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// isNilType checks if a type is the untyped nil
func isNilType(t types.Type) bool {
	// Untyped nil has type "untyped nil" in the type system
	basic, ok := t.(*types.Basic)
	if !ok {
		return false
	}
	return basic.Kind() == types.UntypedNil
}

// isNilCompatible checks if a type can accept nil as a value
// In Go, nil is valid for: pointers, slices, maps, channels, functions, and interfaces
func isNilCompatible(t types.Type) bool {
	switch t.(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return true
	default:
		return false
	}
}
