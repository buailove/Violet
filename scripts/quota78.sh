#!/bin/bash
set -eu
cd "$(dirname "$0")/../quota"
S=${ANDROID_HOME:?}; B=${BT:-$S/build-tools/35.0.0}; J=${JAR:-$S/platforms/android-35/android.jar}
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
"$B/aapt2" link -I "$J" --manifest AndroidManifest.xml -o "$t/app.apk"
java -jar "$S/ecj.jar" -nowarn -1.8 -proc:none -bootclasspath "$J:$B/core-lambda-stubs.jar" -d "$t" *.java
java -cp "$B/lib/d8.jar" com.android.tools.r8.D8 --min-api 30 --lib "$J" --output "$t" "$t"/cn/violet/quota/*.class
(cd "$t";python -c 'import zipfile;zipfile.ZipFile("app.apk","a").write("classes.dex")')
"$B/zipalign" -f 4 "$t/app.apk" "$t/aligned.apk"
apk=../dist/VioletQuota-1.0.apk
"$B/apksigner" sign --ks "${SIGN_DIR:?}/manager.p12" --ks-pass "file:$SIGN_DIR/pwd" --out "$apk" "$t/aligned.apk"
"$B/apksigner" verify --verbose --print-certs "$apk"
