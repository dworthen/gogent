#!/usr/bin/env bash
set -euo pipefail

REPO="dworthen/gogent"
VERSION="latest"
TO="$HOME/.gogent/bin"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --to) TO="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if ! command -v tar &>/dev/null; then
  echo "Error: tar is required but not found." >&2
  exit 1
fi

get_platform() {
  local os arch
  os="$(uname -s)"
  arch="$(uname -m)"

  case "$os" in
    Linux)
      case "$arch" in
        x86_64)  echo "linux-x64" ;;
        aarch64) echo "linux-arm64" ;;
        *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
      esac
      ;;
    Darwin)
      case "$arch" in
        x86_64) echo "darwin-x64" ;;
        arm64)  echo "darwin-arm64" ;;
        *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
      esac
      ;;
    *) echo "Unsupported OS: $os" >&2; exit 1 ;;
  esac
}

download_binary() {
  local platform="$1" tag="$2"
  local assetPattern="${platform}.tar.gz"
  local tmpdir
  tmpdir="$(mktemp -d)"
  trap "rm -rf '$tmpdir'" EXIT


  if [[ $tag == latest ]]; then
    api="https://api.github.com/repos/$REPO/releases/latest"
  else
    api="https://api.github.com/repos/$REPO/releases/tags/$tag"
  fi

  curlCmd="curl -fsSL -H \"Accept: application/vnd.github+json\""
  if [[ -n ${GITHUB_TOKEN:-} ]]; then
    curlCmd="$curlCmd -H \"Authorization: Bearer $GITHUB_TOKEN\""
  fi
  curlCmd="$curlCmd \"$api\""

  json=$(eval "$curlCmd")


  field() { grep -o "\"$1\": *\"[^\"]*\"" | sed 's/.*"\([^"]*\)"$/\1/'; }

  release_tag=$(field tag_name <<<"$json" | head -1)

  # Each asset has exactly one API "url" (.../releases/assets/<id>) and one
  # "browser_download_url", in the same order, so pair them up line by line.
  api_urls=$(field url <<<"$json" | grep '/releases/assets/[0-9]*$' || true)
  dl_urls=$(field browser_download_url <<<"$json" || true)

  asset_url="" url=""
  while IFS=$'\t' read -r a u; do
    # shellcheck disable=SC2053  # unquoted $pattern is intentional (glob match)
    if [[ ${u##*/} == $assetPattern ]]; then asset_url=$a; url=$u; break; fi
  done < <(paste <(printf '%s\n' "$api_urls") <(printf '%s\n' "$dl_urls"))

  [[ -n $url ]] || { echo "No asset matching '$assetPattern' in $REPO $release_tag" >&2; exit 1; }

  name=${url##*/}
  case $name in
    *.tar.gz) base=${name%.tar.gz} ;;
    *.tgz)    base=${name%.tgz} ;;
    *) echo "Asset '$name' is not a .tar.gz/.tgz archive" >&2; exit 1 ;;
  esac

  archive="$tmpdir/$name"
  echo "Downloading $name from $release_tag of $REPO..."
  if [[ -n ${GITHUB_TOKEN:-} ]]; then
    # API asset URL: works for private repos. It redirects to a signed storage
    # URL; curl -L doesn't forward the Authorization header to the other host.
    curl -fsSL -H "Accept: application/octet-stream" -H "Authorization: Bearer $GITHUB_TOKEN" -o "$archive" "$asset_url"
  else
    # Public repos: no token needed, and doesn't count against the API rate limit.
    curl -fsSL -o "$archive" "$url"
  fi

  extract_dir="$tmpdir/$base"
  mkdir -p "$extract_dir"
  echo "Extracting..."
  tar -xzf "$archive" -C "$extract_dir"

  local exe
  exe="$(find "$extract_dir" -name "gogent" -type f | head -n 1)"
  if [[ -z "$exe" ]]; then
    echo "Error: gogent binary not found inside $archive" >&2
    exit 1
  fi

  chmod +x "$exe"
  mkdir -p "$TO"
  mv -f "$exe" "$TO/gogent"
  echo "gogent installed to $TO"
}

add_to_path() {
  local bin_dir
  bin_dir="$(cd "$TO" && pwd)"

  if echo "$PATH" | tr ':' '\n' | grep -qx "$bin_dir"; then
    echo "$bin_dir is already in PATH."
    return
  fi

  local shell_config=""
  case "${SHELL:-}" in
    *zsh)  shell_config="$HOME/.zprofile" ;;
    *bash) shell_config="$HOME/.bashrc" ;;
    *)     shell_config="$HOME/.profile" ;;
  esac

  echo "" >> "$shell_config"
  echo "export PATH=\"$bin_dir:\$PATH\"" >> "$shell_config"
  export PATH="$bin_dir:$PATH"
  echo "Added $bin_dir to PATH in $shell_config"
}

PLATFORM="$(get_platform)"
echo "Detected platform: $PLATFORM"

download_binary "$PLATFORM" "$VERSION"
add_to_path

echo "gogent installed successfully! Restart your terminal and run 'gogent --help' to get started."
