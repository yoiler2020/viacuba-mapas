// Package lugares saca de OpenStreetMap los sitios útiles para el carro (mecánicos, poncheras, servicentros...)
// para que la app los traiga dentro y se vean sin conexión. Datos © OpenStreetMap (ODbL).
package lugares

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"
	"github.com/yoiler2020/viacuba-mapas/internal/grafo"
)

// Lugar es un sitio de OSM. ID es "n123" (punto) o "w456" (edificio o recinto, se usa su centro).
type Lugar struct {
	ID     string  `json:"id"`
	Tipo   string  `json:"tipo"`
	Nombre string  `json:"nombre,omitempty"`
	Tel    string  `json:"tel,omitempty"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

// TipoDeEtiquetas decide qué es un sitio por sus etiquetas de OSM. "" si no interesa.
func TipoDeEtiquetas(t map[string]string) string {
	switch {
	case t["shop"] == "tyres" || t["craft"] == "tyres" || t["service:vehicle:tyres"] == "yes" && t["shop"] != "car_repair":
		return "ponchera"
	case t["amenity"] == "fuel":
		return "servicentro"
	case t["shop"] == "car_repair" || t["amenity"] == "car_repair" || t["craft"] == "car_repair" || t["craft"] == "mechanic":
		if t["car_repair"] == "electrical" || t["service:vehicle:electrical"] == "yes" && t["service:vehicle:car_repair"] != "yes" {
			return "electricista-carros"
		}
		if t["car_repair"] == "bodywork" || t["service:vehicle:body_repair"] == "yes" && t["service:vehicle:car_repair"] != "yes" {
			return "chapista"
		}
		return "mecanico"
	case t["shop"] == "car_parts":
		return "piezas"
	case t["amenity"] == "charging_station":
		return "carga"
	}
	return ""
}

func nombreDe(t map[string]string) string {
	for _, k := range []string{"name:es", "name", "brand", "operator"} {
		if v := strings.TrimSpace(t[k]); v != "" {
			return v
		}
	}
	return ""
}

func telDe(t map[string]string) string {
	for _, k := range []string{"phone", "contact:phone", "mobile", "contact:mobile"} {
		if v := strings.TrimSpace(t[k]); v != "" {
			return v
		}
	}
	return ""
}

// DesdePBF lee el extracto dos veces: la primera busca los sitios, la segunda los puntos de sus edificios.
func DesdePBF(abrir func() (io.ReadCloser, error), caja grafo.Caja) ([]Lugar, error) {
	var out []Lugar
	type pendiente struct {
		l     Lugar
		nodos []int64
	}
	var vias []pendiente
	usados := map[int64]bool{}
	f, err := abrir()
	if err != nil {
		return nil, err
	}
	s := osmpbf.New(context.Background(), f, 2)
	s.SkipRelations = true
	for s.Scan() {
		switch o := s.Object().(type) {
		case *osm.Node:
			t := o.Tags.Map()
			tipo := TipoDeEtiquetas(t)
			if tipo == "" || !caja.Dentro(grafo.Nodo{Lat: o.Lat, Lon: o.Lon}) {
				continue
			}
			out = append(out, Lugar{ID: fmt.Sprintf("n%d", o.ID), Tipo: tipo, Nombre: nombreDe(t), Tel: telDe(t), Lat: o.Lat, Lon: o.Lon})
		case *osm.Way:
			t := o.Tags.Map()
			tipo := TipoDeEtiquetas(t)
			if tipo == "" {
				continue
			}
			p := pendiente{l: Lugar{ID: fmt.Sprintf("w%d", o.ID), Tipo: tipo, Nombre: nombreDe(t), Tel: telDe(t)}}
			for _, n := range o.Nodes {
				p.nodos = append(p.nodos, int64(n.ID))
				usados[int64(n.ID)] = true
			}
			vias = append(vias, p)
		}
	}
	err = s.Err()
	s.Close()
	f.Close()
	if err != nil {
		return nil, err
	}
	if len(vias) > 0 {
		coords := map[int64]grafo.Nodo{}
		f, err = abrir()
		if err != nil {
			return nil, err
		}
		s = osmpbf.New(context.Background(), f, 2)
		s.SkipWays, s.SkipRelations = true, true
		for s.Scan() {
			if n, ok := s.Object().(*osm.Node); ok && usados[int64(n.ID)] {
				coords[int64(n.ID)] = grafo.Nodo{Lat: n.Lat, Lon: n.Lon}
			}
		}
		err = s.Err()
		s.Close()
		f.Close()
		if err != nil {
			return nil, err
		}
		for _, v := range vias {
			if c, ok := Centro(v.nodos, coords); ok && caja.Dentro(c) {
				v.l.Lat, v.l.Lon = c.Lat, c.Lon
				out = append(out, v.l)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	for i := range out {
		out[i].Lat = redondear(out[i].Lat)
		out[i].Lon = redondear(out[i].Lon)
	}
	return out, nil
}

// Centro de un edificio: el promedio de sus puntos (sin repetir el último, que cierra el polígono).
func Centro(nodos []int64, coords map[int64]grafo.Nodo) (grafo.Nodo, bool) {
	if len(nodos) > 1 && nodos[0] == nodos[len(nodos)-1] {
		nodos = nodos[:len(nodos)-1]
	}
	var la, lo float64
	n := 0
	for _, id := range nodos {
		if c, ok := coords[id]; ok {
			la += c.Lat
			lo += c.Lon
			n++
		}
	}
	if n == 0 {
		return grafo.Nodo{}, false
	}
	return grafo.Nodo{Lat: la / float64(n), Lon: lo / float64(n)}, true
}

func redondear(v float64) float64 { return float64(int64(v*1e6+0.5*sign(v))) / 1e6 }

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
