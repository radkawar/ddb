package expr

import (
	"errors"
)

// Sentinel errors for expression building
var (
	// ErrInvalidExpression is returned when an expression is invalid
	ErrInvalidExpression = errors.New("invalid expression")
	
	// ErrInvalidField is returned when a field path is invalid
	ErrInvalidField = errors.New("invalid field path")
	
	// ErrInvalidCondition is returned when a condition expression is invalid
	ErrInvalidCondition = errors.New("invalid condition expression")
	
	// ErrBuildingExpression is returned when building an expression fails
	ErrBuildingExpression = errors.New("error building expression")
	
	// ErrInvalidExpressionType is returned when an expression type is invalid
	ErrInvalidExpressionType = errors.New("invalid expression type")
)