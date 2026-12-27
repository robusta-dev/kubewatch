#!/usr/bin/env bash
set -euo pipefail

CHECK_PACKAGE_FILES="$(cd "$(dirname "$0")/.." && pwd)/scripts/check_package_files.py"
rm -rf ./tmp
mkdir ./tmp
cd ./tmp
helm package ../kubewatch
python3 "$CHECK_PACKAGE_FILES" --root ../kubewatch ./*.tgz
mkdir kubewatch
mv *.tgz ./kubewatch
curl -fsS --retry 3 https://robusta-charts.storage.googleapis.com/index.yaml > index.yaml
helm repo index --merge index.yaml --url https://robusta-charts.storage.googleapis.com ./kubewatch
gsutil rsync -r kubewatch gs://robusta-charts
gsutil setmeta -h "Cache-Control:max-age=0" gs://robusta-charts/index.yaml
cd ../
rm -rf ./tmp
