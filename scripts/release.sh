#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
tag=${TAG:-}
if [[ -z "$tag" ]]; then
    tag=$(git tag --points-at HEAD)
    if [[ -z "$tag" || "$tag" == *$'\n'* ]]; then
        echo "Create a tag at HEAD, or select an existing tag with TAG=vX.Y.Z." >&2
        exit 1
    fi
fi
git check-ref-format "refs/tags/$tag"
commit=$(git rev-parse --verify "refs/tags/$tag^{commit}")
if [[ $(uname -sm) != "Darwin arm64" ]]; then
    echo "Build the release on an Apple Silicon Mac with Xcode Command Line Tools." >&2
    exit 1
fi

if [[ $1 == release ]]; then
    command -v gh >/dev/null || { echo "Install GitHub CLI and run gh auth login." >&2; exit 1; }
    origin=$(git remote get-url --push origin)
    case "$origin" in
        git@github.com:*) repo=${origin#git@github.com:} ;;
        https://github.com/*) repo=${origin#https://github.com/} ;;
        *) echo "Expected a GitHub origin, got $origin" >&2; exit 1 ;;
    esac
    repo=${repo%.git}
    if ! can_push=$(gh api --hostname github.com "repos/$repo" --jq '.permissions.push'); then
        echo "Cannot verify GitHub CLI write access to $repo. Check gh auth status and repository access." >&2
        exit 1
    fi
    if [[ "$can_push" != true ]]; then
        echo "GitHub CLI needs write access to $repo. Select an account or token with write access." >&2
        exit 1
    fi
fi

out="$PWD/cmd/release/$tag"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git archive "$commit" | tar -xf - -C "$work"
(
    cd "$work"
    make test build windows
    tar -czf void_cascador.tar.gz -C cmd void_cascador
)
mkdir -p "$out"
cp "$work/cmd/void_cascador-windows-amd64.exe" "$out/void_cascador.exe"
cp "$work/void_cascador.tar.gz" "$out/"
echo "Built $tag ($commit) in $out"

if [[ $1 == release ]]; then
    git push origin "refs/tags/$tag:refs/tags/$tag"
    gh release create "$tag" --repo "github.com/$repo" --verify-tag --title "$tag" --notes "" \
        "$out/void_cascador.exe" "$out/void_cascador.tar.gz"
fi
