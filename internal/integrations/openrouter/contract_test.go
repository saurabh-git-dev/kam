package openrouter

import (
	"testing"

	"kam/test/contracts/provider"
)

func TestProvider(t *testing.T) { contract.Run(t, New()) }
