#!/usr/bin/env bash
# Runs the checks that a change can break, and remembers what passed, so the same code is not checked twice. Run in Git
# Bash from the repo root:
#   bash scripts/check.sh            per commit: what the changes since main can break
#   bash scripts/check.sh --full     once per finished piece of work: every suite
#   bash scripts/check.sh go web     only these suites
# Suites: build (gofmt, go build, go vet), go (Go and database tests), e2e (the API from end to end), web (types, format,
# lint and tests of the web app) and browser (the web app in a browser).
# --no-skip runs a suite also when it passed on the same code. --base REF compares with REF and not with main.
# For the workflow on GitHub: --plan only prints each suite that the changes can break, with the hash of what it reads,
# and --prepare only makes what the suites share, such as the built web app.
#
# A suite that passes leaves a stamp named after the hash of everything it reads, in $KAM_CHECK_CACHE (by default
# ~/.cache/kam-checks), for all checkouts on the machine. A suite with uncommitted changes in what it reads has no stamp.
cd "$(dirname "${BASH_SOURCE[0]}")/.." || exit 1
. scripts/heavy-run.sh
# The evals cost money. They are never part of a check.
unset KAM_EVAL_ANTHROPIC_KEY

all_suites=(build go e2e web browser)
full= skip=1 base= plan= only_prepare= only_full= named=()
while [ $# -gt 0 ]; do
	case "$1" in
	--full) full=1 ;;
	--no-skip) skip= ;;
	--plan) plan=1 ;;
	--prepare) only_prepare=1 ;;
	--base) base="$2"; shift ;;
	build | go | e2e | web | browser) named+=("$1") ;;
	*) sed -n '2,/^#$/p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2 ;;
	esac
	shift
done

# What each suite reads, as patterns of paths: a change there can break it, and the hash of those files names its stamp.
go_files='^(cmd|internal|test|deploy/slack)/|^go\.(mod|sum)$'
# What the server is made of, without what only the Go tests read.
server='^(cmd|internal|deploy/slack)/|^go\.(mod|sum)$'
go_tests='^internal/.*_test\.go$|^cmd/.*_test\.go$|^test/(database|evals)/'
shared_scripts='^scripts/(check|generate|heavy-run|test-postgres)\.sh$'
declare -A reads=(
	[build]="$go_files|^scripts/(check|generate)\.sh$"
	[go]="$go_files|$shared_scripts|^scripts/(test-db\.sh|fold-prepare\.sql)$|^docs/(routes\.md$|schema/)"
	# kam serves its icons and its page from the built web app.
	[e2e]="$server|^test/|$shared_scripts|^scripts/e2e\.sh$|^ui/(public/|index\.html$|vite\.config\.ts$)"
	[web]="^ui/|^scripts/(check|generate|heavy-run)\.sh$"
	[browser]="$server|^test/harness/|^test/testdb/|$shared_scripts|^scripts/e2e-ui\.sh$|^ui/"
)
declare -A leaves_out=(
	[build]='\.md$'
	[go]='^internal/.*\.md$'
	[e2e]="$go_tests|^internal/.*\.md$"
	[web]='^ui/.*\.md$'
	[browser]="$go_tests|^internal/.*\.md$|^ui/.*(\.md|\.test\.(tsx?|mjs))$"
)

# Lists the files of a commit, each as its hash and its path.
files_of() { git ls-tree -r --format='%(objectname) %(path)' "$1"; }
list_uncommitted() { git status --porcelain --untracked-files=all --no-renames | cut -c4-; }
committed=$(files_of HEAD) || exit 1
uncommitted=$(list_uncommitted)

# matching keeps the lines whose path fits the first pattern and not the second.
matching() {
	wanted="$1" unwanted="$2" awk '{ path = $0; sub(/^[0-9a-f]+ /, "", path) }
		path ~ ENVIRON["wanted"] && path !~ ENVIRON["unwanted"]'
}
read_by() { matching "${reads[$1]}" "${leaves_out[$1]}"; }
hash_of() { git hash-object --stdin; }
is_clean() { [ -z "$(read_by "$1" <<<"$uncommitted")" ]; }

# The web app's client is made from the description of the API, which Go writes. Writing it takes a few seconds, so its
# hash is kept under the hash of the Go files it comes from.
description_sources() { matching "$server" '_test\.go$|\.md$'; }
sources_hash() { files_of "$1" | description_sources | hash_of; }
# write_description writes docs/openapi.json, unless the one there was written from the same commit's files.
write_description() {
	local sources= new
	[ -n "$(description_sources <<<"$uncommitted")" ] || sources=$(sources_hash HEAD)
	if [ -n "$sources" ] && [ -f docs/openapi.json ] && is_made_from description "$sources $(hash_of <docs/openapi.json)"; then
		return 0
	fi
	bash scripts/generate.sh || return 1
	new=$(mktemp)
	go run ./cmd/kam openapi >"$new" && sed -i 's/\r$//' "$new" || return 1
	cmp -s "$new" docs/openapi.json || cp "$new" docs/openapi.json
	rm -f "$new"
	echo "$sources $(hash_of <docs/openapi.json)" >.generate/description
}
# is_made_from answers whether .generate says that the thing of this name was made from files with this hash.
is_made_from() { [ "$(cat ".generate/$1" 2>/dev/null)" = "$2" ]; }
# describe puts the hash of the description in $description. It fails when the Go code does not build.
describe() {
	[ -z "$description" ] || return 0
	local kept=
	if [ -z "$(description_sources <<<"$uncommitted")" ]; then
		kept="$checks_folder/descriptions/$(sources_hash HEAD)"
		if [ -s "$kept" ]; then
			description=$(<"$kept")
			return 0
		fi
	fi
	write_description || return 1
	description=$(hash_of <docs/openapi.json)
	[ -z "$kept" ] || { mkdir -p "${kept%/*}" && echo "$description" >"$kept"; }
}

# hash_suite puts one hash of everything the suite reads, as committed, in $hash.
hash_suite() {
	[ "$1" != web ] || describe || return 1
	hash=$({ read_by "$1" <<<"$committed"; [ "$1" != web ] || echo "$description"; } | hash_of)
}

has_passed() { [ -f "$checks_folder/passed/$1" ]; }

# The commit to compare with: where this branch left main, or, on main, what is not pushed yet.
if [ -z "$base" ]; then
	base=$(git merge-base HEAD main 2>/dev/null)
	[ "$base" != "$(git rev-parse HEAD)" ] || base=$(git merge-base HEAD origin/main 2>/dev/null)
	# A clone with only one branch has nothing to compare with, so every suite counts.
	[ -n "$base" ] || full=1
else
	base=$(git merge-base HEAD "$base") || exit 1
fi
changed=
[ -z "$base" ] || changed=$(git diff --name-only --no-renames "$base" HEAD; echo "$uncommitted")

concerns() {
	[ -n "$full" ] || [ -n "$(read_by "$1" <<<"$changed")" ] && return 0
	# A change to the Go code changes the web app's client only when it changes the description. The one of the base is
	# known when some check ran there; if not, the stamp of the web app decides.
	[ "$1" = web ] && [ -n "$(description_sources <<<"$changed")" ] || return 1
	local before
	before=$(cat "$checks_folder/descriptions/$(sources_hash "$base")" 2>/dev/null)
	describe || return 0
	[ "$before" != "$description" ]
}

# The end-to-end suites of the areas a commit touched, or none to run them all: when a route, a permission, a contract or
# anything else that areas share changed, or more than one area did.
e2e_packages() {
	local path area found= areas=
	while read -r path; do
		area=
		case "$path" in
		internal/core/*/routes.go | internal/core/migrations/*) return ;;
		internal/core/*/*) area="core/$(cut -d/ -f3 <<<"$path")" ;;
		internal/integrations/*/*) area=integrations ;;
		test/core/*/*) area="core/$(cut -d/ -f3 <<<"$path")" ;;
		test/integrations/*) area=integrations ;;
		esac
		[ -n "$area" ] && [ -d "test/$area" ] || return
		[[ " $areas " == *" $area "* ]] || { areas+=" $area"; found+="x"; }
	done < <(read_by e2e <<<"$changed")
	[ "$found" = x ] && echo "./test/${areas# }/..."
}

# The changed modules of the web app, whose tests are enough, or nothing to run them all: when something else changed, such
# as a library, a style or the Go code that the client is made from.
changed_modules() {
	[ -z "$(description_sources <<<"$changed")" ] || return
	local path modules=()
	while read -r path; do
		case "$path" in
		ui/e2e/* | ui/tests/*) ;;
		ui/src/*.ts | ui/src/*.tsx | ui/packages/components/src/*.ts | ui/packages/components/src/*.tsx)
			# The type check finds what still asks for a removed file.
			[ ! -f "$path" ] || modules+=("${path#ui/}")
			;;
		*) return ;;
		esac
	done < <(read_by web <<<"$changed" | sort -u)
	# As many as fit on a command line of Windows.
	[ ${#modules[@]} = 0 ] || [ ${#modules[@]} -gt 200 ] || printf '%s\n' "${modules[@]}"
}

chosen=() not_needed=()
for suite in "${all_suites[@]}"; do
	if [ ${#named[@]} -gt 0 ]; then
		[[ " ${named[*]} " == *" $suite "* ]] && chosen+=("$suite")
	elif [ "$suite" = browser ] && [ -z "$full$plan" ]; then
		concerns browser && only_full=1 || not_needed+=(browser)
	elif concerns "$suite"; then
		chosen+=("$suite")
	else
		not_needed+=("$suite")
	fi
done

if [ -n "$plan" ]; then
	for suite in "${chosen[@]}"; do
		hash_suite "$suite" || exit 1
		echo "$suite $hash"
	done
	exit 0
fi

runs() { [[ " ${to_run[*]} " == *" $1 "* ]]; }

install_packages() { [ -d ui/node_modules ] || pnpm --dir ui install --frozen-lockfile; }

# prepare makes what the suites share, before they start: the generated Go code, the API client and the built web app.
prepare() {
	runs build || runs go || runs e2e || runs browser && { bash scripts/generate.sh || return 1; }
	runs web || runs e2e || runs browser || return 0
	mkdir -p .generate
	write_description || return 1
	local sources files
	sources=$(cat docs/openapi.json ui/packages/api/openapitools.json ui/packages/api/scripts/generate.mjs | hash_of)
	if ! is_made_from client "$sources" || [ ! -f ui/packages/api/src/generated/index.ts ]; then
		install_packages && (cd ui && node packages/api/scripts/generate.mjs --without-go) || return 1
		echo "$sources" >.generate/client
	fi
	files=$(comm -23 <(git ls-files -co --exclude-standard ui | LC_ALL=C sort) <(git ls-files -d ui | LC_ALL=C sort) |
		matching '' '^ui/(e2e|tests)/|\.test\.tsx?$|\.md$')
	sources=$({ echo "$sources"; echo "$files"; git hash-object --stdin-paths <<<"$files"; } | hash_of)
	if ! is_made_from app "$sources" || [ ! -f internal/platform/web/dist/index.html ]; then
		install_packages && pnpm --dir ui exec vite build || return 1
		echo "$sources" >.generate/app
	fi
	! runs web && ! runs browser || install_packages
}

if [ -n "$only_prepare" ]; then
	to_run=("${all_suites[@]}")
	prepare
	exit
fi

mkdir -p "$checks_folder/passed" "$checks_folder/logs" || exit 1
find "$checks_folder/passed" "$checks_folder/descriptions" -type f -mtime +60 -delete 2>/dev/null
find "$checks_folder/logs" -mindepth 1 -maxdepth 1 -mtime +7 -exec rm -rf {} + 2>/dev/null

declare -A stamp part
to_run=() skipped=()
for suite in "${chosen[@]}"; do
	# Without --full and without a name, a suite may run only the part that the changes can break.
	part[$suite]=
	if [ -z "$full" ] && [ ${#named[@]} = 0 ]; then
		[ "$suite" = e2e ] && part[e2e]=$(e2e_packages)
		[ "$suite" = web ] && part[web]=$(changed_modules)
	fi
	if is_clean "$suite"; then
		if ! hash_suite "$suite"; then
			echo "The Go code does not build, so the description of the API can't be written." >&2
			exit 1
		fi
		whole="$suite-$hash"
		stamp[$suite]="$whole"
		[ -z "${part[$suite]}" ] || stamp[$suite]="$suite-$hash-$(hash_of <<<"${part[$suite]}")"
		if [ -n "$skip" ] && { has_passed "$whole" || has_passed "${stamp[$suite]}"; }; then
			skipped+=("$suite")
			continue
		fi
	fi
	to_run+=("$suite")
done

logs="$checks_folder/logs/$(date +%Y%m%d-%H%M%S)-$$"
declare -A result seconds
failed=()

# Runs the commands given as "name: command" at once, then shows the output of each in turn.
together() {
	local folder one name status=0
	folder=$(mktemp -d)
	for one in "$@"; do
		name="${one%%: *}"
		(eval "${one#*: }" >"$folder/$name" 2>&1; echo $? >"$folder/$name.status") &
	done
	wait
	for one in "$@"; do
		name="${one%%: *}"
		[ "$(<"$folder/$name.status")" = 0 ] && echo "=== $name: ok" || { echo "=== $name: FAILED"; status=1; }
		cat "$folder/$name"
	done
	rm -rf "$folder"
	return $status
}

run_build() {
	together 'gofmt: files=$(gofmt -l cmd internal test deploy) && echo "$files" && [ -z "$files" ]' \
		'build: go build ./...' 'vet: go vet ./... && go vet -tags e2e ./test/...'
}
run_go() { bash scripts/test-db.sh ./...; }
run_e2e() { bash scripts/e2e.sh ${part[e2e]}; }
run_web() {
	local tests="vitest run"
	[ -z "${part[web]}" ] || tests="vitest related --run --passWithNoTests $(tr '\n' ' ' <<<"${part[web]}")"
	cd ui || return 1
	together 'types: pnpm exec tsc --noEmit' 'format and lint: pnpm check' "components: pnpm exec $tests" 'node: node --test tests/*.test.mjs'
}
run_browser() { E2E_UI_SKIP_BUILD=1 bash scripts/e2e-ui.sh; }

run_suite() {
	local began=$SECONDS code=1
	"run_$1" >"$logs/$1.log" 2>&1 && code=0
	echo "$code $((SECONDS - began))" >"$logs/$1.result"
}

if [ ${#to_run[@]} -gt 0 ]; then
	trap 'kill $(jobs -p) 2>/dev/null; end_heavy_run' EXIT
	begin_heavy_run || exit 1
	mkdir -p "$logs"
	echo "Running ${to_run[*]}. Logs: $logs"
	if ! prepare >"$logs/prepare.log" 2>&1; then
		tail -n 60 "$logs/prepare.log"
		echo "The generated code or the web app could not be made: $logs/prepare.log" >&2
		exit 1
	fi
	# The browser tests measure what is on the screen in time, so they run when the others are done.
	for suite in "${to_run[@]}"; do [ "$suite" = browser ] || run_suite "$suite" & done
	wait
	! runs browser || run_suite browser
	# Someone may have changed the code meanwhile.
	committed_after=$(files_of HEAD)
	uncommitted=$(list_uncommitted)
	for suite in "${to_run[@]}"; do
		read -r result[$suite] seconds[$suite] <"$logs/$suite.result"
		if [ "${result[$suite]}" != 0 ]; then
			failed+=("$suite")
			echo
			echo "─── $suite failed: $logs/$suite.log"
			grep -nE -A 8 -e '--- FAIL|^panic:|─── |FAILED$|^FAIL|error TS|^ FAIL|^not ok' "$logs/$suite.log" | cut -c1-400 | head -n 100
			tail -n 30 "$logs/$suite.log"
		elif [ -n "${stamp[$suite]}" ] && [ "$committed" = "$committed_after" ] && is_clean "$suite"; then
			echo "$(git rev-parse HEAD) $(date -u +%FT%TZ)" >"$checks_folder/passed/${stamp[$suite]}"
		fi
	done
fi

# The report that the run-tests skill asks for.
echo
echo "Checked $(git log -1 --format='%h %s')$([ -z "$uncommitted" ] || echo ', with uncommitted changes')"
for suite in "${to_run[@]}"; do
	what=
	[ -z "${part[$suite]}" ] || what=" (only $(tr '\n' ' ' <<<"${part[$suite]}" | sed 's/ $//'))"
	[ "${result[$suite]}" = 0 ] && word=passed || word=FAILED
	kept=
	[ -n "${stamp[$suite]}" ] || kept=", no stamp: it has uncommitted changes"
	echo "  $suite: $word in ${seconds[$suite]} s$what$kept"
done
for suite in "${skipped[@]}"; do echo "  $suite: skipped, it passed on the same code"; done
for suite in "${not_needed[@]}"; do echo "  $suite: not needed for this change"; done
[ -z "$only_full" ] || echo "  browser: left for --full"
[ ${#failed[@]} = 0 ]
