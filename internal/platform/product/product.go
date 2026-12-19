// Package product is the product's name, written in one place. Every name people see comes from here, and
// internal/layout_test.go fails when the name is written in a string anywhere else.
package product

// Name is the product's name as people see it.
const Name = "kam"

// Module is the path of the Go module, which starts every import path. It is a name of the code, not one people see.
const Module = "kam"
