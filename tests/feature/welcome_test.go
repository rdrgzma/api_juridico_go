package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestHomeRendersPublicCalculator(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Public/Calculadora").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("indices").Has("hoje")
		})
}
