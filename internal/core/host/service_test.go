package host

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/core/app"

	"github.com/google/uuid"
)

// TestBoundToNobody keeps services bound to no person from acting at all: every method of every bound service answers
// host.ErrNoActor before it reads anything, which a zero App, with no database, would fail at.
func TestBoundToNobody(t *testing.T) {
	s := NewService(&app.App{})
	boundToNobody(t, reflect.ValueOf(s.Services("slack").As(uuid.Nil)))
	boundToNobody(t, reflect.ValueOf(unit{hostCore{s, "slack"}, nil}.As(uuid.Nil)))
}

// boundToNobody calls every method of every service of services, a host.PersonServices or host.PersonServicesInTx bound to no person.
func boundToNobody(t *testing.T, services reflect.Value) {
	t.Helper()
	if services.NumField() == 0 {
		t.Fatalf("%s has no services", services.Type())
	}
	for i := range services.NumField() {
		service := services.Field(i)
		name := services.Type().Field(i).Name
		if service.IsNil() {
			t.Errorf("%s has no %s", services.Type().Name(), name)
			continue
		}
		for m := range service.NumMethod() {
			method := service.Method(m)
			args := make([]reflect.Value, method.Type().NumIn())
			for a := range args {
				args[a] = reflect.Zero(method.Type().In(a))
			}
			args[0] = reflect.ValueOf(context.Background())
			out := method.Call(args)
			err, _ := out[len(out)-1].Interface().(error)
			if !errors.Is(err, host.ErrNoActor) {
				t.Errorf("%s.%s.%s bound to nobody answers %v, not host.ErrNoActor", services.Type().Name(), name, service.Type().Method(m).Name, err)
			}
		}
	}
}
