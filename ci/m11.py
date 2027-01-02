"""Bangun paket kontrak VulnSight dan periksa konsistensi sumber tanpa server."""
import argparse
import datetime as dt
import hashlib
import json
import re
import sys
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile

import yaml

ROOT = Path(__file__).resolve().parents[1]
API = ROOT / 'apps/api/internal'
SPEC = ROOT / 'docs/api/openapi.yaml'
METHODS = {'get', 'put', 'post', 'delete', 'patch', 'options', 'head', 'trace'}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def build(folder, negative):
    spec = yaml.safe_load(SPEC.read_text(encoding='utf-8'))
    require(isinstance(spec, dict) and isinstance(spec.get('paths'), dict),
            'Format OpenAPI tidak sesuai.')
    if negative:
        # Ubah hanya dokumen yang dibaca ke memori. File proyek tetap utuh.
        paths = spec['paths']
        require('/ready' in paths and '/readiness' not in paths,
                'Prasyarat demo tidak terpenuhi.')
        paths['/readiness'] = paths.pop('/ready')
        print('DEMO    OpenAPI di memori: /ready -> /readiness')
    sql_files = sorted((API / 'migrations').glob('*.sql'))
    require(sql_files, 'Migrasi SQL tidak ditemukan.')
    tables = []
    for path in sql_files:
        up = path.read_text(encoding='utf-8').split('-- +goose Down')[0]
        require('-- +goose Up' in up, 'Bagian Up tidak ditemukan.')
        tables.extend(re.findall(r'(?im)^\s*CREATE\s+TABLE\s+(\w+)\s*\(', up))
    bundle = folder / 'kontrak.zip'
    with ZipFile(bundle, 'w', compression=ZIP_DEFLATED) as out:
        out.writestr('openapi.json', json.dumps(spec, indent=2, sort_keys=True))
        out.writestr('tabel.json', json.dumps(sorted(tables), indent=2))
    print(f'BUILD   kontrak.zip | {len(sql_files)} migrasi | {len(tables)} tabel')
    return bundle


def check(bundle):
    with ZipFile(bundle) as z:
        require(z.testzip() is None, 'Arsip tidak dapat dibaca.')
        spec = json.loads(z.read('openapi.json'))
        tables = json.loads(z.read('tabel.json'))
    go = (API / 'persistence/models.go').read_text(encoding='utf-8')
    models = re.findall(r'TableName\(\)\s+string\s*\{\s*return\s+"(\w+)"', go)
    require(tables and len(tables) == len(set(tables)) and sorted(models) == tables,
            'Daftar tabel SQL dan GORM berbeda atau berulang.')
    require({'ml_predictions', 'priority_decisions'} <= set(tables),
            'Tabel prediksi dan keputusan analis harus terpisah.')
    print(f'CHECK   SQL = GORM | {len(models)} nama tabel cocok')
    router = (API / 'httpapi/router.go').read_text(encoding='utf-8')
    routes = {m + ' ' + p for m, p in re.findall(
        r'(?m)^\s*r\.(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|TRACE)\(\s*"([^"]+)"', router)}
    docs = {m.upper() + ' ' + p for p, block in spec['paths'].items()
            for m in block if m in METHODS}
    require(routes and routes == docs, 'Rute Go dan OpenAPI berbeda.\n'
            '        Hanya di Go: ' + ', '.join(sorted(routes-docs)) + '\n'
            '        Hanya di OpenAPI: ' + ', '.join(sorted(docs-routes)))
    print('CHECK   Go = OpenAPI | ' + ', '.join(sorted(routes)))
    for path, codes in [('/health', {'200'}), ('/ready', {'200', '503'})]:
        responses = spec['paths'].get(path, {}).get('get', {}).get('responses', {})
        require(codes <= set(responses), 'Respons OpenAPI kurang untuk ' + path)
    print('CHECK   OpenAPI | /health 200 | /ready 200, 503')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--demo-gagal', action='store_true',
                        help='Uji negatif dengan mengganti /ready di memori.')
    args = parser.parse_args()
    now = dt.datetime.now(dt.timezone(dt.timedelta(hours=7)))
    run = now.strftime('%Y%m%d-%H%M%S-%f')
    print(f'RUN     {run} WIB | ' + ('demo-gagal' if args.demo_gagal else 'verify'))
    print(f'ENV     Python {sys.version.split()[0]} | PyYAML {yaml.__version__}')
    try:
        dest = ROOT / 'build' / 'm11' / run
        dest.parent.mkdir(parents=True, exist_ok=True)
        with TemporaryDirectory(dir=dest.parent) as tmp:
            bundle = build(Path(tmp), args.demo_gagal)
            check(bundle)
            require(not args.demo_gagal, 'Pemeriksaan tidak mendeteksi kesalahan demo.')
            digest = hashlib.sha256(bundle.read_bytes()).hexdigest()
            dest.mkdir()
            bundle.replace(dest / bundle.name)
            print('SIMPAN  ' + (dest / bundle.name).relative_to(ROOT).as_posix())
            print('SHA256  ' + digest)
        print('HASIL   LULUS | exit 0')
        return 0
    except (ValueError, OSError, yaml.YAMLError, TypeError, KeyError) as err:
        # Hindari mencetak isi konfigurasi, path absolut, dan data lingkungan.
        print('ERROR   ' + (str(err) if type(err) is ValueError else type(err).__name__))
        print('HASIL   GAGAL | tidak ada paket baru | exit 1')
        return 1


if __name__ == '__main__':
    sys.exit(main())
