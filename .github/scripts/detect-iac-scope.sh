#!/usr/bin/env bash
# Chooses whether a pull request runs the slow jobs of the IaC generator.
#
# Reads the changed file paths on stdin. Prints one GitHub step output:
#   slow=true|false   run the generator tests and the future-change probe
#
# The slow jobs read only the files below: the generator, the generated resources, their manifests,
# and the list that names them, the clientset that the SDK check loads, the shared helpers, and the pinned
# SDK (go.mod, go.sum). A pull request that changes none of them cannot change their result.
# The cheap checks of the generator run for every pull request. Every push to master runs all.
#
# Keep this list in step with the jobs: when a slow job starts to read another path, add it.
set -euo pipefail

inputs='^(tools/iac-codegen/|manifests/|internal/provider/(generated/|codegen\.go$)|internal/clientset/|internal/utils/|go\.(mod|sum)$|\.github/(workflows/build\.yml$|scripts/detect-iac-scope))'

slow=false
while IFS= read -r file; do
  [[ -z $file ]] && continue
  if [[ $file =~ $inputs ]]; then
    slow=true
  fi
done

echo "slow=$slow"
