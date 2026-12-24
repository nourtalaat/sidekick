#!/bin/sh
# Writes the tools part of the validator image's NOTICE, which follows the
# Go modules part in cmd/sidekick-validate/NOTICE. For each tool that
# scripts/validator-tools.sh installed (promtool, tofu and each provider),
# it copies the tool's own license and notice files and links to its
# source. Then it lists every Go module linked into those binaries, read
# from their build information with `go version -m`, with each module's
# license and notice files, fetched through the Go module proxy by
# `go mod download`, which checks them against the checksum database.
#
# The validator image's release build runs this. With "false" as the
# second argument the modules are left out of the output, for test builds
# that should not download every module. The list is still read and
# checked, so a program without modules, or an entry that the release build
# could not download, fails a test build too.
#
# Usage: scripts/validator-notice.sh <tools dir> [true|false]
set -eu

tools=$1
list_modules=${2:-true}

. "$(dirname "$0")/notice-lib.sh"

work=$(mktemp -d)
trap 'rm -r "$work"' EXIT

printf '\n%s\n%s\n%s\n' "$rule" "TOOLS IN THE VALIDATOR IMAGE" "$rule"
cat <<'EOF'

The validator image ships these programs unchanged, as their projects
release them. Each one's own license and notice files follow, with a link
to its source code. The Mozilla Public License 2.0 covers OpenTofu and the
three OpenTofu providers; their source code is available at those links.
EOF

# problem reports one thing that would leave modules out of the NOTICE.
problem() {
	echo "validator-notice: $1" >&2
	problems=true
}

# modules prints the Go modules in the output of `go version -m`, each as
# path@version. Each dep line names a module; a => line after it names the
# module that replaced it. A replacement by a directory of the tool's own
# repository has a path that starts with ./, ../ or /, or no version, or
# the version "(devel)". It cannot be downloaded, so the module it replaced
# stays in the list: the directory is its copy of that module, under the
# same license.
modules() {
	awk '
		$1 == "dep" { if (pending != "") print pending; pending = $2 "@" $3; next }
		$1 == "=>" && ($2 ~ /^\.?\.?\// || $3 == "" || $3 == "(devel)" || $3 ~ /^h1:/) { next }
		$1 == "=>" { pending = $2 "@" $3; next }
		END { if (pending != "") print pending }
	' "$1"
}

# download gets the modules of a list into the module cache, with one
# `go mod download` for all of them, which keeps its connections to the
# module proxy open. With one process per module, each opens its own
# connections, and the build failed when one of those many hundreds got no
# answer in time. A download that still fails is tried again, a fixed
# number of times; modules that are in the cache by then are not fetched
# twice. Go's error for each module goes to standard error.
download() {
	attempt=1

	until xargs go mod download -json <"$1" >"$work/downloads"; do
		echo "validator-notice: download attempt $attempt of $download_attempts failed for:" >&2
		awk '
			$1 == "\"Path\":" { path = $2 }
			$1 == "\"Version\":" { version = $2 }
			$1 == "\"Error\":" { print path "@" version; print }
		' "$work/downloads" | sed 's/^"\(.*\)",@"\(.*\)",$/\1@\2/' >&2

		if [ "$attempt" -ge "$download_attempts" ]; then
			return 1
		fi

		attempt=$((attempt + 1))
		sleep "$download_wait"
	done
}

download_attempts=3
download_wait=10
problems=false
: >"$work/all"

while read -r name version source binary; do
	section "$name $version" "$tools/licenses/$name"
	printf '\nSource code: %s\n' "$source"

	case "$binary" in
	*.zip)
		mkdir "$work/$name"
		unzip -q -d "$work/$name" "$tools/$binary"
		program=$(find "$work/$name" -maxdepth 1 -type f -name "$name"'_*')
		;;
	*)
		program="$tools/$binary"
		;;
	esac

	if [ ! -f "$program" ]; then
		problem "$name: the program is not in $binary"
	elif ! go version -m "$program" >"$work/buildinfo"; then
		problem "$name: go version -m cannot read the program"
	else
		modules "$work/buildinfo" >"$work/linked"
		if [ ! -s "$work/linked" ]; then
			problem "$name: the program lists no Go modules"
		fi

		cat "$work/linked" >>"$work/all"
	fi
done <"$tools/tools.txt"

LC_ALL=C sort -u "$work/all" >"$work/modules"

if grep -Ev '^[^@[:space:]]+@v[0-9][^@[:space:]]*$' "$work/modules" >"$work/bad"; then
	problem "not a module path and version, so it cannot be downloaded: $(cat "$work/bad")"
fi

if [ "$problems" = true ]; then
	exit 1
fi

printf '\n%s\n%s\n%s\n' "$rule" "GO MODULES LINKED INTO THE TOOLS" "$rule"

if [ "$list_modules" != "true" ]; then
	printf '\nThe module list is left out of this test build of the image.\n'
	exit 0
fi

cat <<'EOF'

promtool, tofu and the providers are Go programs. These are the modules
linked into them, as their build information lists them, each with its
license and notice files.
EOF

if ! download "$work/modules"; then
	exit 1
fi

failed=""
while read -r module; do
	if ! go_module_section "$module"; then
		failed="$failed $module"
	fi
done <"$work/modules"

if [ -n "$failed" ]; then
	echo "validator-notice: could not get the license files of:$failed" >&2
	exit 1
fi
