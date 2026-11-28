// palla-lugares saca de OpenStreetMap los mecánicos, poncheras y servicentros de la caja, para la app.
//
//	go run ./cmd/palla-lugares -pbf cuba-latest.osm.pbf -caja -82.55,22.95,-82.10,23.20 -salida habana.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/yoiler2020/viacuba-mapas/internal/grafo"
	"github.com/yoiler2020/viacuba-mapas/internal/lugares"
)

func main() {
	pbf := flag.String("pbf", "", "extracto de OpenStreetMap (.osm.pbf)")
	cajaTxt := flag.String("caja", "-82.55,22.95,-82.10,23.20", "oeste,sur,este,norte")
	salida := flag.String("salida", "habana.json", "archivo de salida")
	flag.Parse()
	var c grafo.Caja
	if _, err := fmt.Sscanf(*cajaTxt, "%f,%f,%f,%f", &c.Oeste, &c.Sur, &c.Este, &c.Norte); err != nil {
		log.Fatalf("caja mal escrita: %v", err)
	}
	l, err := lugares.DesdePBF(func() (io.ReadCloser, error) { return os.Open(*pbf) }, c)
	if err != nil {
		log.Fatal(err)
	}
	b, err := json.Marshal(map[string]any{"fuente": "© OpenStreetMap (ODbL)", "lugares": l})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*salida, b, 0o644); err != nil {
		log.Fatal(err)
	}
	cuenta := map[string]int{}
	for _, x := range l {
		cuenta[x.Tipo]++
	}
	log.Printf("lugares: %d %v (%.0f KB)", len(l), cuenta, float64(len(b))/1e3)
}
