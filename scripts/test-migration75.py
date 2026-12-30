"""Run the installer with fake service binaries and no Android or root access."""
import base64, gzip, hashlib, subprocess, tempfile
from pathlib import Path
root=Path(__file__).resolve().parents[1]
def digest(b):
    return hashlib.sha256(b).hexdigest()
def monitor(label):
    return ('''#!/bin/sh
# '''+label+'''
case "$1" in
 check) echo V60_OK;;
 verify) echo V21_API_OK;;
 activate) mv .next monitor; echo 升级成功 >upgrade.status;;
esac
''').encode()
with tempfile.TemporaryDirectory() as tmp:
    d=Path(tmp)
    src=(root/'scripts/migrate75').read_text()
    old,new=monitor('old'),monitor('new')
    src=src.replace('SETUP_DIGEST',digest(new)).replace('OLD_DIGESTS',digest(old)).replace('VERSION_CASES',digest(old)+') version=7.4 ;;')
    src=src.replace('/data/adb/violet3',tmp).replace('/data/adb/service.d/violet31.sh',tmp+'/boot').replace('$(id -u)','0')
    src=src.replace('$(getprop ro.product.device)','violet').replace('$(getprop ro.build.version.release)','17')
    installer=d/'setup'
    installer.write_bytes(src.encode()+base64.encodebytes(gzip.compress(new)))
    for name in ['boot','boot31','pid','start','stop','settings.json']:
        (d/name).write_text('test')
    (d/'owner').write_text('violet3-preview-1')
    def run(expected,*args):
        r=subprocess.run(['sh',str(installer),*args],capture_output=True,text=True)
        assert r.stdout.strip().endswith(expected),(r.stdout,r.stderr)
        assert (d/'settings.json').read_text()=='test'
    (d/'monitor').write_bytes(b'unsupported')
    run('VERSION')
    (d/'monitor').write_bytes(old)
    (d/'monitor').chmod(0o700)
    (d/'hotspot.pending').touch()
    run('BUSY')
    (d/'hotspot.pending').unlink()
    run('MIGRATED')
    assert (d/'monitor').read_bytes()==new and (d/'backup-before75').read_bytes()==old
    run('CURRENT')
    run('MIGRATED','restore')
    assert (d/'monitor').read_bytes()==old
    print('Migration and rollback simulation passed')
