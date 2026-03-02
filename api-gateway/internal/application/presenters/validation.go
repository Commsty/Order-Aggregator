package presenters

import (
	apperr "api-gateway/internal/application/errors"
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ValidationPresenter struct {
	tagErrorMap map[string]map[string]error
}

func NewValidationPresenter() *ValidationPresenter {
	return &ValidationPresenter{
		tagErrorMap: map[string]map[string]error{
			"uuid4": {
				"UserID":     apperr.ErrIncorrectUserIDFormat,
				"CafeID":     apperr.ErrIncorrectCafeIDFormat,
				"MenuItemID": apperr.ErrIncorrectItemIDFormat,
				"SizeID":     apperr.ErrIncorrectSizeIDFormat,
				"ToppingID":  apperr.ErrIncorrectToppingIDFormat,
			},
			"required": {
				"UserID":     apperr.ErrIncorrectUserIDFormat,
				"CafeID":     apperr.ErrIncorrectCafeIDFormat,
				"MenuItemID": apperr.ErrIncorrectItemIDFormat,
				"SizeID":     apperr.ErrIncorrectSizeIDFormat,
				"ToppingID":  apperr.ErrIncorrectToppingIDFormat,
				"Portion":    apperr.ErrEmptyPortion,
				"Quantity":   apperr.ErrNoQuantity,
			},
			"gt": {
				"Quantity": apperr.ErrIncorrectQuantity,
				"Portion":  apperr.ErrIncorrectPortion,
			},
			"min": {
				"Positions": apperr.ErrNoPositionsInOrder,
			},
		},
	}
}

// "Positions[0].MenuItemID" -> "MenuItemID"
//
//	"Positions[0].Toppings[0].ToppingID" -> "ToppingID"
//
//	"CafeID" -> "CafeID"
func (p ValidationPresenter) extractFieldName(fullPath string) string {
	parts := strings.Split(fullPath, ".")
	lastPart := parts[len(parts)-1]

	if before, _, ok := strings.Cut(lastPart, "["); ok {
		return before
	}

	return lastPart
}

func (p ValidationPresenter) PresentError(e error) error {
	valErrs, ok := e.(validator.ValidationErrors)
	if !ok {
		return &apperr.AppError{
			Group: apperr.Internal,
			Err:   apperr.ErrInternal,
		}
	}

	valErr := valErrs[0]
	fieldName := p.extractFieldName(valErr.Field())
	tag := valErr.Tag()

	if fieldName == "Positions" && (tag == "min" || tag == "required") {
		return &apperr.AppError{
			Group:    apperr.Validation,
			Err:      apperr.ErrNoPositionsInOrder,
			Metadata: map[string]string{"field": fieldName},
		}
	}

	tagMap, exists := p.tagErrorMap[tag]
	if !exists {
		return &apperr.AppError{
			Group:    apperr.Validation,
			Err:      errors.New("validation failed"),
			Metadata: map[string]string{"field": fieldName},
		}
	}

	if err, exists := tagMap[fieldName]; exists {
		return &apperr.AppError{
			Group:    apperr.Validation,
			Err:      err,
			Metadata: map[string]string{"field": fieldName},
		}
	}

	return &apperr.AppError{
		Group:    apperr.Validation,
		Err:      errors.New("unknown validation error"),
		Metadata: map[string]string{"field": fieldName},
	}
}
