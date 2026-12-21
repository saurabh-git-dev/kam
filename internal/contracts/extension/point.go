// Package extension is how core declares a place that providers fill, such as code hosts or AI models. A new point is
// one variable of Point in the package that uses it; nothing here changes.
package extension

import (
	"fmt"
	"slices"
	"sync"
)

type Point[T any] struct {
	Name string

	mu  sync.RWMutex
	all []Kinded[T]
}

type Kinded[T any] struct {
	Kind string
	Impl T
}

// A kind implements a point once.
func (p *Point[T]) Implement(kind string, impl T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if slices.ContainsFunc(p.all, func(one Kinded[T]) bool { return one.Kind == kind }) {
		panic(fmt.Sprintf("extension: %s implements %s twice", kind, p.Name))
	}
	p.all = append(p.all, Kinded[T]{kind, impl})
}

func (p *Point[T]) All() []Kinded[T] {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.all)
}
