#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
sdk=${ANDROID_SDK_ROOT:-${ANDROID_HOME:?Set ANDROID_HOME}}
bt="$sdk/build-tools/${BUILD_TOOLS_VERSION:-35.0.0}"
platform="$sdk/platforms/android-35/android.jar"
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
mkdir -p assets "$out/classes" "$out/dex"
python3 panel.py
cp ../dist/Violet41.sh assets/Violet41.sh
"$bt/aapt2" compile --dir res -o "$out/res.zip"
"$bt/aapt2" link -I "$platform" --manifest AndroidManifest.xml -A assets --java "$out" -o "$out/base.apk" "$out/res.zip"
javac -encoding UTF-8 -source 8 -target 8 -bootclasspath "$platform:$bt/core-lambda-stubs.jar" -d "$out/classes" *.java "$out"/cn/violet/manager/R.java
"$bt/d8" --min-api 30 --lib "$platform" --output "$out/dex" "$out"/classes/cn/violet/manager/*.class
python3 - "$out" <<'PY'
import sys,zipfile
with zipfile.ZipFile(sys.argv[1]+"/base.apk","a") as apk:
    apk.write(sys.argv[1]+"/dex/classes.dex","classes.dex")
PY
"$bt/zipalign" -f 4 "$out/base.apk" "$out/aligned.apk"
"$bt/apksigner" sign --ks "${KEYSTORE:?Set KEYSTORE}" --out VioletManager-local.apk "$out/aligned.apk"
"$bt/apksigner" verify --verbose VioletManager-local.apk
