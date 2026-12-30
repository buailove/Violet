"""Embed the verified, offline, one-time migration in the new client."""
import base64, gzip, hashlib, subprocess
from pathlib import Path
root = Path(__file__).resolve().parents[1]
def package(code):
    raw = (root / f'dist/Violet{code}.sh').read_bytes()
    head, payload = raw.split(b'\nPAYLOAD\n', 1)
    h = hashlib.sha256(gzip.decompress(base64.b64decode(payload))).hexdigest()
    if not head.endswith(h.encode()):
        raise ValueError(code)
    return h, payload
old = {n: package(n)[0] for n in range(71,75)}
digest, payload = package(75)
script = Path(__file__).with_name('migrate75').read_text()
script = script.replace('SETUP_DIGEST', digest).replace('OLD_DIGESTS','|'.join(old.values()))
script = script.replace('VERSION_CASES','\n  '.join(f'{h}) version=7.{n%10} ;;' for n,h in old.items()))
subprocess.run(['sh','-n'],input=script.encode(),check=True)
out = root / 'manager/assets/migration75.sh'
out.write_bytes(script.encode()+payload)
print(hashlib.sha256(out.read_bytes()).hexdigest())
