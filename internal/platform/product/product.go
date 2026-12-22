// Package product is the product's name, written in one place. Every name people see comes from here, and
// internal/layout_test.go fails when the name is written in a string anywhere else.
package product

const Name = "kam"

// Module is the path of the Go module, which starts every import path. It is a name of the code, not one people see.
const Module = "kam"

// Repository is the product's repository on GitHub, where its releases are published. The web app's productSite is
// its page.
const Repository = "saurabh-git-dev/kam"

// Version is the released version, such as 0.1.0. The Dockerfile sets it when a release is built.
var Version = "dev"
