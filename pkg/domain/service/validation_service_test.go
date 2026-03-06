// pkg/domain/service/validation_service_test.go
package service_test

import (
	"testing"

	"github.com/abhipray-cpu/morpheus/pkg/domain/service"
	"github.com/stretchr/testify/assert"
)

func TestValidationService_Validate_AcceptsValidInput(t *testing.T) {
	svc := service.NewValidationService()

	err := svc.Validate("test")
	assert.NoError(t, err)
}

func TestValidationService_Validate_RejectsNilInput(t *testing.T) {
	svc := service.NewValidationService()

	err := svc.Validate(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nil")
}

func TestValidationService_ValidateTransformer_AcceptsValidTransformer(t *testing.T) {
	svc := service.NewValidationService()

	err := svc.ValidateTransformer("transformer")
	assert.NoError(t, err)
}

func TestValidationService_ValidateTransformer_RejectsNil(t *testing.T) {
	svc := service.NewValidationService()

	err := svc.ValidateTransformer(nil)
	assert.Error(t, err)
}

func TestValidationService_ValidateChain_AcceptsValidChain(t *testing.T) {
	svc := service.NewValidationService()

	chain := []any{"t1", "t2", "t3"}
	err := svc.ValidateChain(chain)
	assert.NoError(t, err)
}

func TestValidationService_ValidateChain_RejectsEmpty(t *testing.T) {
	svc := service.NewValidationService()

	err := svc.ValidateChain([]any{})
	assert.Error(t, err)
}

func TestValidationService_ValidateChain_RejectsNilElements(t *testing.T) {
	svc := service.NewValidationService()

	chain := []any{"t1", nil, "t3"}
	err := svc.ValidateChain(chain)
	assert.Error(t, err)
}
