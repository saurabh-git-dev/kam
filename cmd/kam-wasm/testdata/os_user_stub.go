//go:build js || wasip1

package user

import "errors"

var errNoUser = errors.New("user: not supported on wasm")

func current() (*User, error)                { return &User{Uid: "0", Gid: "0", Username: "kam", HomeDir: "/"}, nil }
func lookupUser(string) (*User, error)       { return nil, errNoUser }
func lookupUserId(string) (*User, error)     { return nil, errNoUser }
func lookupGroup(string) (*Group, error)     { return nil, errNoUser }
func lookupGroupId(string) (*Group, error)   { return nil, errNoUser }
func listGroups(*User) ([]string, error)     { return nil, errNoUser }
