#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:?usage: verify.sh VERSION}"

status=0

check() {
  local name="$1" pattern="$2" description
  description="$(file -b -)"

  if echo "$description" | grep -q "$pattern"; then
    echo "ok    $name"
  else
    echo "FAIL  $name: expected $pattern, got: $description"
    status=1
  fi
}

check_binary() {
  local path="$1" pattern="$2"

  if [ ! -f "$path" ]; then
    echo "FAIL  $path: missing"
    status=1
    return
  fi

  check "$path" "$pattern" < "$path"
}

check_package() {
  local path="$1" pattern="$2"

  if [ ! -f "$path" ]; then
    echo "FAIL  $path: missing"
    status=1
    return
  fi

  case "$path" in
    *.deb) bsdtar -xOf "$path" 'data.tar.*' | bsdtar -xOf - ./usr/bin/jump | check "$path" "$pattern" ;;
    *.rpm) bsdtar -xPOf "$path" /usr/bin/jump | check "$path" "$pattern" ;;
  esac
}

check_binary  jump_linux_amd64_binary                "ELF 64-bit .*x86-64"
check_binary  jump_linux_arm_binary                  "ELF 64-bit .*aarch64"
check_binary  jump_osx                               "Mach-O 64-bit .*x86_64"
check_binary  jump_osx_arm64                         "Mach-O 64-bit .*arm64"
check_binary  jump_windows_amd64_binary.exe          "PE32+ .*x86-64"
check_package "jump_${VERSION}_amd64.deb"            "ELF 64-bit .*x86-64"
check_package "jump-${VERSION}-1.x86_64.rpm"         "ELF 64-bit .*x86-64"
check_package "jump_${VERSION}_arm64.deb"            "ELF 64-bit .*aarch64"
check_package "jump-${VERSION}-1.aarch64.rpm"        "ELF 64-bit .*aarch64"

exit "$status"
