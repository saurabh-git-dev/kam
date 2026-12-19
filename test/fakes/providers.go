package fakes

import "kam/internal/integrations/all"

// A test that uses this package gets the providers registered, as the server has them, without starting one.
func init() { all.MustRegister() }
