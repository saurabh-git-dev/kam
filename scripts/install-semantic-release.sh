#!/usr/bin/env bash
# Puts go-semantic-release and the plugins that kam uses into a folder, for Linux on amd64:
# bash scripts/install-semantic-release.sh FOLDER
# Every file is checked, also one that is there already. The tool would otherwise fetch the newest plugins by itself,
# unchecked. To change a version, change its line below with the new checksum.
set -euo pipefail
folder="$1"
get() { # checksum, path in the folder, address after github.com/go-semantic-release/
	local file="$folder/$2"
	mkdir -p "$(dirname "$file")"
	[ -f "$file" ] || curl -fsSL --retry 3 -o "$file" "https://github.com/go-semantic-release/$3"
	echo "$1  $file" | sha256sum --check --quiet || { rm -f "$file"; echo "$2 is not the expected file."; exit 1; }
	chmod +x "$file"
}
plugins=.semrel/linux_amd64
get b8f518b1aeb1d1742f4e6e91a179b707cea4309a64fe3854f465bf724f04f6d3 semantic-release \
	semantic-release/releases/download/v2.31.0/semantic-release_v2.31.0_linux_amd64
get 992632c67f20338ff76dc81d7672f5eca51b8df3b690e5d0eb35ea4cf0a2de61 \
	$plugins/commit-analyzer-default/1.15.0/commit-analyzer-cz_v1.15.0_linux_amd64 \
	commit-analyzer-cz/releases/download/v1.15.0/commit-analyzer-cz_v1.15.0_linux_amd64
get 166ba31b826f5e60d1b53a1190b2340e989295f35a28c45d668be1679b9b18ff \
	$plugins/changelog-generator-default/1.15.0/changelog-generator-default_v1.15.0_linux_amd64 \
	changelog-generator-default/releases/download/v1.15.0/changelog-generator-default_v1.15.0_linux_amd64
get 1d2cc41c6775b216a158cdbb3f5e801e1ad2447632504e5e6ba035c577c76f1d \
	$plugins/provider-git/1.13.0/provider-git_v1.13.0_linux_amd64 \
	provider-git/releases/download/v1.13.0/provider-git_v1.13.0_linux_amd64
get dabae834fd205ac7171692f9c90c00864be569702f2116cbea453de95a9b18a4 \
	$plugins/condition-default/1.11.0/condition-default_v1.11.0_linux_amd64 \
	condition-default/releases/download/v1.11.0/condition-default_v1.11.0_linux_amd64
