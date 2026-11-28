package grafo

import (
	"context"
	"io"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"
)

// DesdePBF lee un extracto .osm.pbf (por ejemplo cuba-latest.osm.pbf de Geofabrik) y arma el grafo de la caja.
// abrir se llama dos veces: una para las vías y otra para los puntos que usan.
func DesdePBF(abrir func() (io.ReadCloser, error), caja Caja) (*Grafo, error) {
	var vias []Via
	usados := map[int64]bool{}
	f, err := abrir()
	if err != nil {
		return nil, err
	}
	s := osmpbf.New(context.Background(), f, 2)
	s.SkipNodes, s.SkipRelations = true, true
	for s.Scan() {
		w, ok := s.Object().(*osm.Way)
		if !ok {
			continue
		}
		vel, sentido, nombre, ok := ViaDeEtiquetas(w.Tags.Map())
		if !ok {
			continue
		}
		v := Via{Nombre: nombre, Vel: vel, Sentido: sentido}
		for _, n := range w.Nodes {
			v.Nodos = append(v.Nodos, int64(n.ID))
			usados[int64(n.ID)] = true
		}
		vias = append(vias, v)
	}
	err = s.Err()
	s.Close()
	f.Close()
	if err != nil {
		return nil, err
	}

	nodos := map[int64]Nodo{}
	f, err = abrir()
	if err != nil {
		return nil, err
	}
	s = osmpbf.New(context.Background(), f, 2)
	s.SkipWays, s.SkipRelations = true, true
	for s.Scan() {
		n, ok := s.Object().(*osm.Node)
		if ok && usados[int64(n.ID)] {
			nodos[int64(n.ID)] = Nodo{n.Lat, n.Lon}
		}
	}
	err = s.Err()
	s.Close()
	f.Close()
	if err != nil {
		return nil, err
	}
	return Armar(vias, nodos, caja), nil
}
