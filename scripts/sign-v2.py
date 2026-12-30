"""Sign an already reviewed release. The key stays outside the repository."""
import pathlib,base64,json,hashlib,subprocess,tempfile,gzip,argparse
root=pathlib.Path(__file__).resolve().parents[1]
arg=argparse.ArgumentParser()
arg.add_argument('key',type=pathlib.Path)
arg.add_argument('code',type=int)
arg.add_argument('notes')
a=arg.parse_args()
if a.key.resolve().is_relative_to(root):raise SystemExit('Keep the release key outside the repo')
pub=subprocess.check_output(['openssl','pkey','-in',a.key,'-pubout','-outform','DER'])[-32:]
assert base64.b64encode(pub).decode()==(root/'ota/release-v2.pub').read_text().strip()
raw=(root/f'dist/Violet{a.code}.sh').read_bytes()
program=gzip.decompress(base64.b64decode(raw.split(b'\nPAYLOAD\n',1)[1]))
data=json.dumps(dict(Code=a.code,Target='violet-android17-arm64',Digest=hashlib.sha256(program).hexdigest(),Notes=a.notes),ensure_ascii=False).encode()
with tempfile.NamedTemporaryFile() as f:
 f.write(data);f.flush()
 signature=subprocess.check_output(['openssl','pkeyutl','-sign','-inkey',a.key,'-rawin','-in',f.name])
env=dict(Payload=base64.b64encode(data).decode(),Signature=base64.b64encode(signature).decode())
(root/'releases/stable-v2.json').write_text(json.dumps(env)+'\n')
