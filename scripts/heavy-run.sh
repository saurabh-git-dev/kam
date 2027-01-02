# A limit on heavy runs for the whole machine, for the scripts that source this file: at most KAM_HEAVY_RUNS (2 by
# default) at a time, in all checkouts together. Each holds a folder in $KAM_CHECK_CACHE/heavy-runs.
checks_folder="${KAM_CHECK_CACHE:-$HOME/.cache/kam-checks}"

# process_start tells two processes with the same number apart. It is empty when the process is gone.
process_start() {
	if [ -d /proc/self ]; then
		sed 's/.*) //' "/proc/$1/stat" 2>/dev/null | cut -d' ' -f20
	else
		ps -o lstart= -p "$1" 2>/dev/null
	fi
}

# is_left_behind answers whether the folder's holder is gone. One without a holder is being taken this moment, unless it
# is a minute old.
is_left_behind() {
	local pid start
	if { read -r pid && read -r start; } 2>/dev/null <"$1/holder"; then
		[ "$(process_start "$pid")" != "$start" ]
	else
		[ -n "$(find "$1" -maxdepth 0 -mmin +1 2>/dev/null)" ]
	fi
}

# free_left_behind removes a folder whose holder is gone. Only one script at a time does, so none removes a folder that
# another took a moment ago.
free_left_behind() {
	local guard="$checks_folder/heavy-runs/guard"
	mkdir "$guard" 2>/dev/null || { [ -n "$(find "$guard" -maxdepth 0 -mmin +1 2>/dev/null)" ] && rmdir "$guard" 2>/dev/null; return; }
	is_left_behind "$1" && rm -rf "$1"
	rmdir "$guard"
}

# begin_heavy_run waits for a free place and takes it until end_heavy_run. A script that another one started inside its
# own place needs none.
begin_heavy_run() {
	[ -z "$KAM_IN_HEAVY_RUN" ] || return 0
	local most="${KAM_HEAVY_RUNS:-2}" waited= n place
	mkdir -p "$checks_folder/heavy-runs" || return 1
	while true; do
		for n in $(seq "$most"); do
			place="$checks_folder/heavy-runs/$n"
			[ -d "$place" ] && is_left_behind "$place" && free_left_behind "$place"
			if mkdir "$place" 2>/dev/null; then
				printf '%s\n%s\n%s\n' $$ "$(process_start $$)" "$PWD" >"$place/holder"
				heavy_run_place="$place"
				export KAM_IN_HEAVY_RUN=1
				return 0
			fi
		done
		if [ -z "$waited" ]; then
			echo "Waiting for one of $most heavy runs to end (KAM_HEAVY_RUNS changes how many may run):" >&2
			sed -s -n 3p "$checks_folder"/heavy-runs/*/holder 2>/dev/null | sed 's/^/  /' >&2
			waited=1
		fi
		sleep 2
	done
}

end_heavy_run() {
	[ -z "$heavy_run_place" ] || rm -rf "$heavy_run_place"
}
