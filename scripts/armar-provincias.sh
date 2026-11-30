#!/usr/bin/env bash
# Arma los paquetes de provincia que la app baja o importa: out/provincias/<id>.zip con
#   provincia.json, mapa.pmtiles (Protomaps, hasta zoom 15), rutas.grafo y lugares.json (de OpenStreetMap).
# Uso: scripts/armar-provincias.sh [id ...]   (sin ids: todas menos La Habana, que va dentro de la app)
# Necesita internet, curl, jq, zip, Go y pmtiles. Datos © OpenStreetMap (ODbL) y Protomaps.
set -euo pipefail
cd "$(dirname "$0")/.."

# id|nombre|oeste,sur,este,norte (cajas con un margen: mejor que sobre que falte)
PROVINCIAS="
pinar-del-rio|Pinar del Río|-84.96,21.75,-83.05,22.95
artemisa|Artemisa|-83.20,22.45,-82.35,23.05
mayabeque|Mayabeque|-82.30,22.55,-81.55,23.20
matanzas|Matanzas|-81.90,22.00,-80.50,23.25
cienfuegos|Cienfuegos|-80.95,21.80,-80.05,22.50
villa-clara|Villa Clara|-80.45,22.00,-79.25,23.15
sancti-spiritus|Sancti Spíritus|-80.05,21.45,-78.95,22.65
ciego-de-avila|Ciego de Ávila|-79.20,21.20,-78.10,22.65
camaguey|Camagüey|-78.60,20.45,-76.90,22.50
las-tunas|Las Tunas|-77.40,20.50,-76.30,21.35
holguin|Holguín|-76.70,20.30,-74.65,21.25
granma|Granma|-77.75,19.80,-76.10,20.75
santiago-de-cuba|Santiago de Cuba|-76.70,19.85,-75.05,20.45
guantanamo|Guantánamo|-75.55,19.85,-74.10,20.55
isla-de-la-juventud|Isla de la Juventud|-83.25,21.40,-82.50,21.95
"

PBF=.cache/cuba-latest.osm.pbf
mkdir -p .cache out/provincias
if [ ! -s "$PBF" ]; then
  curl -fL --retry 3 -o "$PBF.tmp" https://download.geofabrik.de/central-america/cuba-latest.osm.pbf
  mv "$PBF.tmp" "$PBF"
fi

BUILD=$(curl -fsS https://build-metadata.protomaps.dev/builds.json 2>/dev/null | jq -r '.[-1].key' || true)
if [ -z "$BUILD" ] || [ "$BUILD" = "null" ]; then
  for d in $(seq 0 20); do
    f="$(date -u -d "-$d day" +%Y%m%d).pmtiles"
    if curl -fsI "https://build.protomaps.com/$f" >/dev/null 2>&1; then BUILD=$f; break; fi
  done
fi
[ -n "$BUILD" ] || { echo "No encontré ningún mapa de Protomaps" >&2; exit 1; }
FECHA=$(date -u +%Y-%m-%d)

# Toda Cuba, ligera: el mapa hasta zoom 10 (para ver la isla y elegir un punto en cualquier provincia) y solo las
# carreteras, para los viajes entre provincias. La app la baja sola al empezar.
if [ $# -eq 0 ] || printf '%s\n' "$@" | grep -qx cuba; then
  echo "== Cuba entera"
  CAJA_CUBA="-85.10,19.75,-74.05,23.35"
  T=$(mktemp -d)
  pmtiles extract "https://build.protomaps.com/$BUILD" "$T/mapa.pmtiles" --bbox="$CAJA_CUBA" --maxzoom=10
  (go run ./cmd/palla-grafo -pbf "$PBF" -caja "$CAJA_CUBA" -carreteras -salida "$T/rutas.grafo")
  jq -n --arg caja "$CAJA_CUBA" --arg fecha "$FECHA" --arg mapa "$BUILD" \
    '{id: "cuba", nombre: "Cuba entera", caja: $caja, fecha: $fecha, mapa: $mapa}' > "$T/provincia.json"
  rm -f out/provincias/cuba.zip
  (cd "$T" && zip -q -0 "$OLDPWD/out/provincias/cuba.zip" mapa.pmtiles && zip -q -9 "$OLDPWD/out/provincias/cuba.zip" provincia.json rutas.grafo)
  ls -lh out/provincias/cuba.zip
  rm -rf "$T"
fi

echo "$PROVINCIAS" | while IFS='|' read -r id nombre caja; do
  [ -n "$id" ] || continue
  if [ $# -gt 0 ] && ! printf '%s\n' "$@" | grep -qx "$id"; then continue; fi
  echo "== $nombre ($caja)"
  T=$(mktemp -d)
  pmtiles extract "https://build.protomaps.com/$BUILD" "$T/mapa.pmtiles" --bbox="$caja" --maxzoom=15
  (go run ./cmd/palla-grafo -pbf "$PBF" -caja "$caja" -salida "$T/rutas.grafo")
  (go run ./cmd/palla-lugares -pbf "$PBF" -caja "$caja" -salida "$T/lugares.json")
  jq -n --arg id "$id" --arg nombre "$nombre" --arg caja "$caja" --arg fecha "$FECHA" --arg mapa "$BUILD" \
    '{id: $id, nombre: $nombre, caja: $caja, fecha: $fecha, mapa: $mapa}' > "$T/provincia.json"
  rm -f "out/provincias/$id.zip"
  # El mapa ya va comprimido: se guarda tal cual (más rápido de abrir en el teléfono).
  (cd "$T" && zip -q -0 "$OLDPWD/out/provincias/$id.zip" mapa.pmtiles && zip -q -9 "$OLDPWD/out/provincias/$id.zip" provincia.json rutas.grafo lugares.json)
  ls -lh "out/provincias/$id.zip"
  rm -rf "$T"
done
