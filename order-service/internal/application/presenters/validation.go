package presenters

import (
	apperr "order-service/internal/application/errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ValidationPresenter struct {
	tagErrorMap map[string]map[string]error
}

func NewValidationPresenter() *ValidationPresenter {
	return &ValidationPresenter{
		tagErrorMap: map[string]map[string]error{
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

// "Positions[0].MenuItemID" -> "MenuItemID", "CafeID" -> "CafeID"
func (p ValidationPresenter) extractFieldName(fullPath string) string {
	parts := strings.Split(fullPath, ".")
	last := parts[len(parts)-1]
	if before, _, ok := strings.Cut(last, "["); ok {
		return before
	}
	return last
}

func (p ValidationPresenter) PresentError(e error) error {
	const op = "presenters.PresentError"

	valErrs, ok := e.(validator.ValidationErrors)
	if !ok {
		return &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrTypeAssertion,
			Group:         apperr.Validation,
			ClientError:   apperr.ErrUnknown,
		}
	}

	valErr := valErrs[0]
	fieldName := p.extractFieldName(valErr.Field())
	tag := valErr.Tag()

	if fieldName == "Positions" && (tag == "min" || tag == "required") {
		return &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrLogic,
			Group:         apperr.Validation,
			ClientError:   apperr.ErrNoPositionsInOrder,
			Metadata:      map[string]string{"field": fieldName},
		}
	}

	tagMap, exists := p.tagErrorMap[tag]
	if !exists {
		return &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrUnknown,
			Group:         apperr.Validation,
			ClientError:   apperr.ErrUnknown,
			Metadata:      map[string]string{"field": fieldName},
		}
	}

	if err, exists := tagMap[fieldName]; exists {
		return &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrLogic,
			Group:         apperr.Validation,
			ClientError:   err,
			Metadata:      map[string]string{"field": fieldName},
		}
	}

	return &apperr.AppError{
		Op:            op,
		InternalError: apperr.ErrUnknown,
		Group:         apperr.Validation,
		ClientError:   apperr.ErrUnknown,
		Metadata:      map[string]string{"field": fieldName},
	}
}
