package database

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// oneTestVariable is set in the processes that run one test each. It names the folder they may leave files in for the
// process that started them.
const oneTestVariable = "KAM_ONE_TEST_FOLDER"

// inOneProcess are the flags whose result is one file or list for the whole package, so the tests stay in one process.
var inOneProcess = []string{"list", "bench", "fuzz", "coverprofile", "cpuprofile", "memprofile", "blockprofile", "mutexprofile", "trace"}

// runAlone are the tests that fail when a query takes too long, so each runs after the others, with the machine to itself.
var runAlone = []string{"TestBoardLoading", "TestScale"}

// testsToSplit lists the tests to run each in a process of its own, all at once as far as -parallel allows. The tests
// set what a whole process shares, such as the HTTP client of Slack and the registered providers, so they cannot run
// side by side in one. It is empty when they should run here: one test, a choice of subtests, or a profile.
func testsToSplit() []string {
	value := func(name string) string { return flag.Lookup("test." + name).Value.String() }
	if os.Getenv(oneTestVariable) != "" || strings.Contains(value("run"), "/") {
		return nil
	}
	for _, name := range inOneProcess {
		if value(name) != "" {
			return nil
		}
	}
	chosen, err := regexp.Compile(value("run"))
	if err != nil {
		return nil // The tests say what is wrong with it.
	}
	list, err := exec.Command(os.Args[0], "-test.list", ".").Output()
	if err != nil {
		return nil
	}
	var names []string
	for line := range strings.Lines(string(list)) {
		if name := strings.TrimSpace(line); strings.HasPrefix(name, "Test") && chosen.MatchString(name) {
			names = append(names, name)
		}
	}
	if len(names) < 2 {
		return nil
	}
	return names
}

// runEach runs every test in a process of its own, shows the output of each in one piece and answers whether all
// passed. A process checks its own answers against their declarations, as TestMain does.
func runEach(names []string, folder string, out io.Writer) bool {
	var args []string
	for _, arg := range os.Args[1:] {
		// Without this log go test does not reuse an earlier result, which it could not know to be out of date.
		if !strings.HasPrefix(arg, "-test.run=") && !strings.HasPrefix(arg, "-test.testlogfile=") {
			args = append(args, arg)
		}
	}
	atOnce, err := strconv.Atoi(flag.Lookup("test.parallel").Value.String())
	if err != nil {
		atOnce = 1
	}
	var (
		mu      sync.Mutex
		running sync.WaitGroup
		free    = make(chan struct{}, atOnce)
		passed  = true
	)
	run := func(name string) {
		free <- struct{}{}
		running.Go(func() {
			defer func() { <-free }()
			command := exec.Command(os.Args[0], append([]string{"-test.run=^" + name + "$"}, args...)...)
			command.Env = append(os.Environ(), oneTestVariable+"="+folder)
			// Open as long as this process runs: endWithParent reads it.
			_, err := command.StdinPipe()
			var output []byte
			if err == nil {
				output, err = command.CombinedOutput()
			}
			mu.Lock()
			defer mu.Unlock()
			// The line that ends a process belongs to the whole package, which says it once.
			output = bytes.TrimSuffix(output, []byte("PASS\n"))
			_, _ = out.Write(output)
			if err != nil {
				passed = false
				if _, exited := errors.AsType[*exec.ExitError](err); !exited {
					fmt.Fprintf(out, "%s did not run: %v\n", name, err)
				}
			}
		})
	}
	for _, name := range names {
		if !slices.Contains(runAlone, name) {
			run(name)
		}
	}
	running.Wait()
	for _, name := range names {
		if slices.Contains(runAlone, name) {
			run(name)
			running.Wait()
		}
	}
	return passed
}

// endWithParent ends this process when the one that started it is gone, so an interrupted run leaves none behind.
func endWithParent() {
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(1)
}

// writeAnswered leaves the routes this process got an answer of for readAnswered.
func writeAnswered(folder string, answered map[string]bool) error {
	var text strings.Builder
	for route := range answered {
		fmt.Fprintln(&text, route)
	}
	return os.WriteFile(filepath.Join(folder, fmt.Sprintf("answered-%d", os.Getpid())), []byte(text.String()), 0o644)
}

func readAnswered(folder string) (map[string]bool, error) {
	files, err := filepath.Glob(filepath.Join(folder, "answered-*"))
	if err != nil {
		return nil, err
	}
	answered := map[string]bool{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		for route := range strings.Lines(string(text)) {
			answered[strings.TrimSpace(route)] = true
		}
	}
	return answered, nil
}
