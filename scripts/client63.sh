#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../manager"
S=${ANDROID_HOME:?}
B=${BT:-$S/build-tools/35.0.0}
J=${JAR:-$S/platforms/android-35/android.jar}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/classes"
python panel.py
python ../scripts/package75.py
python ../scripts/package79.py
"$B/aapt2" compile --dir res -o "$tmp/res.zip"
"$B/aapt2" link -I "$J" --manifest AndroidManifest.xml -A assets --java "$tmp/classes" -o "$tmp/base.apk" "$tmp/res.zip"
java -jar "$S/ecj.jar" -nowarn -1.8 -proc:none -bootclasspath "$J:$B/core-lambda-stubs.jar" -d "$tmp/classes" *.java "$tmp/classes/cn/violet/manager2/R.java"
java -cp "$B/lib/d8.jar" com.android.tools.r8.D8 --min-api 30 --lib "$J" --output "$tmp" "$tmp/classes/cn/violet/manager2/"*.class
(cd "$tmp";python -c 'import zipfile;zipfile.ZipFile("base.apk","a").write("classes.dex")')
"$B/zipalign" -f 4 "$tmp/base.apk" "$tmp/aligned.apk"
apk=../dist/VioletManager-6.3.apk
"$B/apksigner" sign --ks "${SIGN_DIR:?}/manager.p12" --ks-pass "file:$SIGN_DIR/pwd" --out "$apk" "$tmp/aligned.apk"
"$B/apksigner" verify --verbose --print-certs "$apk"
"$B/aapt" dump badging "$apk" | sed -n '1,4p'
