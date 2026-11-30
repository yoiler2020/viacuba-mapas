// palla-grafo arma la red de calles para las rutas sin conexión de la app.
//
//	go run ./cmd/palla-grafo -pbf cuba-latest.osm.pbf -caja -82.55,22.95,-82.10,23.20 -salida habana.grafo
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/yoiler2020/viacuba-mapas/internal/grafo"
)

func main() {
	pbf := flag.String("pbf", "", "extracto de OpenStreetMap (.osm.pbf)")
	cajaTxt := flag.String("caja", "-82.55,22.95,-82.10,23.20", "oeste,sur,este,norte")
	salida := flag.String("salida", "habana.grafo", "archivo de salida")
	carreteras := flag.Bool("carreteras", false, "solo carreteras (de autopista a terciaria): la red de toda Cuba para los viajes entre provincias")
	flag.Parse()
	if *carreteras {
		for k := range grafo.Velocidades {
			if !grafo.EsCarretera(k) {
				delete(grafo.Velocidades, k)
			}
		}
	}
	var c grafo.Caja
	if _, err := fmt.Sscanf(*cajaTxt, "%f,%f,%f,%f", &c.Oeste, &c.Sur, &c.Este, &c.Norte); err != nil {
		log.Fatalf("caja mal escrita: %v", err)
	}
	g, err := grafo.DesdePBF(func() (io.ReadCloser, error) { return os.Open(*pbf) }, c)
	if err != nil {
		log.Fatal(err)
	}
	if len(g.Nodos) < 1000 {
		log.Fatalf("muy pocas calles (%d puntos): ¿la caja está bien?", len(g.Nodos))
	}
	f, err := os.Create(*salida)
	if err != nil {
		log.Fatal(err)
	}
	if err := grafo.Escribir(f, g); err != nil {
		log.Fatal(err)
	}
	f.Close()
	st, _ := os.Stat(*salida)
	log.Printf("grafo: %d puntos, %d tramos, %d nombres, %.1f MB", len(g.Nodos), len(g.Aristas), len(g.Nombres), float64(st.Size())/1e6)
}
