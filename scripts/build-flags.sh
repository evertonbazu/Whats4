# The checkout version is used unless the release workflow supplies one.
version=${BUILD_VERSION:-$(tr -d '\r\n' < VERSION)}
build_flags="-X main.buildType=${BUILD_TYPE:-release}"
build_flags+=" -s -w -X main.version=$version"
build_flags+=" -X main.commit=${GITHUB_SHA:-$(git rev-parse HEAD)}"
build_flags+=" -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
