package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"kam/internal/core/accounts"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

// resetAccount gives someone who is locked out a new password and takes away their two-step sign-in. Without
// --password it asks for the password, hidden, at the terminal, or reads one line when its input is not a terminal.
func resetAccount(ctx context.Context, db *pgxpool.Pool, email string, flags []string) error {
	password, given := "", false
	for i := 0; i < len(flags); i++ {
		switch {
		case flags[i] == "--password" && i+1 < len(flags):
			password, given = flags[i+1], true
			i++
		case strings.HasPrefix(flags[i], "--password="):
			password, given = strings.TrimPrefix(flags[i], "--password="), true
		default:
			return errors.New("usage: kam account reset EMAIL [--password PASSWORD]")
		}
	}
	if !given {
		var err error
		if password, err = askPassword(); err != nil {
			return err
		}
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := accounts.ResetAccount(ctx, tx, email, password); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Println("The account has the new password, its two-step sign-in was reset, and passwords are allowed. Its sessions ended.")
	return nil
}

func askPassword() (string, error) {
	in := int(os.Stdin.Fd())
	if !term.IsTerminal(in) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("give the new password with --password, or on the input")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		value, err := term.ReadPassword(in)
		fmt.Fprintln(os.Stderr)
		return string(value), err
	}
	first, err := read("New password: ")
	if err != nil {
		return "", err
	}
	again, err := read("The same again: ")
	if err != nil {
		return "", err
	}
	if first != again {
		return "", errors.New("the two passwords differ")
	}
	return first, nil
}
