// Package extension is how core declares a place that providers fill, such as code hosts or AI models. A new point is
// one variable of Point in the package that uses it; nothing here changes.
package extension

import (
	"fmt"
	"slices"
	"sync"
)

// Point is one extension point and what the providers gave it, in the order they registered.
type Point[T any] struct {
	// Name is what the point is called, such as codehost or inference.
	Name string

	mu  sync.RWMutex
	all []Kinded[T]
}

// Kinded is what one provider gave a point.
type Kinded[T any] struct {
	Kind string
	Impl T
}

// Implement adds what a provider of this kind gives the point. A kind implements a point once.
func (p *Point[T]) Implement(kind string, impl T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if slices.ContainsFunc(p.all, func(one Kinded[T]) bool { return one.Kind == kind }) {
		panic(fmt.Sprintf("extension: %s implements %s twice", kind, p.Name))
	}
	p.all = append(p.all, Kinded[T]{kind, impl})
}

// All is what the providers gave, in the order they registered.
func (p *Point[T]) All() []Kinded[T] {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.all)
}
