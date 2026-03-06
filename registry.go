package morpheus

import (
	"github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)

// DefaultRegistry returns a TransformerRegistry pre-loaded with all
// built-in zero-configuration transformers. Transformers that require
// parameters (like Replace, Add, Substring, SchemaValidator) are not
// included — register them yourself with the specific config you need.
//
//	registry := morpheus.DefaultRegistry()
//	t, _ := registry.Get("uppercase")
//	result, _ := t.Transform(ctx, "hello")
func DefaultRegistry() *entity.TransformerRegistry {
	r := entity.NewTransformerRegistry()

	// String transformers (no params)
	r.Register(entity.NewUpperCaseTransformer())
	r.Register(entity.NewLowerCaseTransformer())
	r.Register(entity.NewTrimTransformer())

	// Validation transformers
	r.Register(entity.NewValidateEmailTransformer())
	r.Register(entity.NewValidateURLTransformer())
	r.Register(entity.NewValidatePhoneTransformer())
	r.Register(entity.NewValidateIPTransformer())

	// Normalization transformers
	r.Register(entity.NewNormalizePhoneTransformer())
	r.Register(entity.NewNormalizeEmailTransformer())
	r.Register(entity.NewNormalizeNameTransformer())
	r.Register(entity.NewNormalizeAddressTransformer())

	// Privacy transformers
	r.Register(entity.NewMaskEmailTransformer())
	r.Register(entity.NewMaskPhoneTransformer())
	r.Register(entity.NewHashStringTransformer())
	r.Register(entity.NewTokenizeStringTransformer())

	// Utility transformers (no params)
	r.Register(entity.NewReverseTransformer())
	r.Register(entity.NewCountCharactersTransformer())

	// Mapping transformers
	r.Register(entity.NewSetValueTransformer())

	// Flatten / Unflatten (default "." separator)
	r.Register(entity.NewFlattenTransformer(""))
	r.Register(entity.NewUnflattenTransformer(""))

	// Aggregation transformers
	r.Register(entity.NewAggregationTransformer(entity.AggSum))
	r.Register(entity.NewAggregationTransformer(entity.AggAvg))
	r.Register(entity.NewAggregationTransformer(entity.AggMin))
	r.Register(entity.NewAggregationTransformer(entity.AggMax))
	r.Register(entity.NewAggregationTransformer(entity.AggCount))
	r.Register(entity.NewAggregationTransformer(entity.AggMedian))

	return r
}
