# Mapas de VíaCuba

Los mapas de cada provincia de Cuba para la app **VíaCuba**, para usarla sin conexión. Hay uno por provincia y cada uno trae:

- `mapa.pmtiles`: el mapa, de [Protomaps](https://protomaps.com), hasta zoom 15.
- `rutas.grafo`: las calles para calcular rutas en el teléfono.
- `lugares.json`: mecánicos, poncheras, servicentros, piezas y puntos de carga de OpenStreetMap.
- `provincia.json`: cuál es y de qué fecha.

La app los baja de [la última release](../../releases/latest). También se pueden pasar de un teléfono a otro por Zapya o Bluetooth: en la app, en **Ajustes → Provincia → Importar archivo**.

## Cómo se arman

`scripts/armar-provincias.sh [id ...]` baja el extracto de Cuba de [Geofabrik](https://download.geofabrik.de/central-america/cuba.html), recorta cada provincia y la empaqueta en `out/provincias/<id>.zip`. La tarea «Publicar provincias» lo hace cada mes y publica una release nueva.

Ids: `pinar-del-rio`, `artemisa`, `mayabeque`, `matanzas`, `cienfuegos`, `villa-clara`, `sancti-spiritus`, `ciego-de-avila`, `camaguey`, `las-tunas`, `holguin`, `granma`, `santiago-de-cuba`, `guantanamo`, `isla-de-la-juventud`. La Habana va dentro de la app.

## Licencia de los datos

Datos © colaboradores de [OpenStreetMap](https://www.openstreetmap.org/copyright), bajo la licencia ODbL. Mapa base de Protomaps, a partir de OpenStreetMap.
