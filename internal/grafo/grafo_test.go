package grafo

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestEtiquetas(t *testing.T) {
	if _, _, _, ok := ViaDeEtiquetas(map[string]string{"highway": "footway"}); ok {
		t.Fatal("una acera no es para carros")
	}
	if _, _, _, ok := ViaDeEtiquetas(map[string]string{"highway": "residential", "access": "private"}); ok {
		t.Fatal("privada no")
	}
	v, s, n, ok := ViaDeEtiquetas(map[string]string{"highway": "primary", "oneway": "yes", "name": "Calle 23", "maxspeed": "40"})
	if !ok || v != 40 || s != 1 || n != "Calle 23" {
		t.Fatal(v, s, n, ok)
	}
	_, s, _, _ = ViaDeEtiquetas(map[string]string{"highway": "tertiary", "junction": "roundabout"})
	if s != 1 {
		t.Fatal("las rotondas son de un sentido")
	}
	_, _, n, _ = ViaDeEtiquetas(map[string]string{"highway": "trunk", "ref": "Autopista Nacional"})
	if n != "Autopista Nacional" {
		t.Fatal(n)
	}
}

func TestArmar(t *testing.T) {
	nodos := map[int64]Nodo{
		1: {23.10, -82.40}, 2: {23.10, -82.39}, 3: {23.11, -82.39}, 4: {23.11, -82.40},
		9: {23.50, -82.40}, // fuera de la caja
		7: {23.15, -82.30}, 8: {23.15, -82.31}, // calle suelta, sin conexión
	}
	vias := []Via{
		{Nodos: []int64{1, 2, 3}, Nombre: "Calle A", Vel: 25},
		{Nodos: []int64{3, 4}, Nombre: "Calle B", Vel: 25, Sentido: 1},
		{Nodos: []int64{4, 9}, Nombre: "Fuera", Vel: 25},
		{Nodos: []int64{7, 8}, Nombre: "Suelta", Vel: 25},
	}
	g := Armar(vias, nodos, Caja{-82.55, 22.95, -82.10, 23.20})
	if len(g.Nodos) != 4 {
		t.Fatalf("debe quedarse con la parte conectada más grande dentro de la caja: %d nodos", len(g.Nodos))
	}
	// 1-2 y 2-3 en dos sentidos (4 aristas) + 3→4 (1).
	if len(g.Aristas) != 5 || g.Inicio[len(g.Inicio)-1] != 5 {
		t.Fatalf("aristas: %+v", g.Aristas)
	}
	for i := 0; i+1 < len(g.Inicio); i++ {
		for k := g.Inicio[i]; k < g.Inicio[i+1]; k++ {
			if g.Aristas[k].A != int32(i) {
				t.Fatal("aristas mal agrupadas")
			}
		}
	}
	if d := g.Aristas[0].Dm; d < 10000 || d > 10500 {
		t.Fatalf("0,01° de longitud a 23° son unos 1024 m: %d dm", d)
	}
	var buf bytes.Buffer
	if err := Escribir(&buf, g); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if string(b[:4]) != "PLR1" || binary.LittleEndian.Uint32(b[4:]) != 4 || binary.LittleEndian.Uint32(b[8:]) != 5 {
		t.Fatalf("cabecera: %x", b[:16])
	}
	want := 16 + 4*8 + 5*4 + 5*13
	for _, s := range g.Nombres {
		want += 2 + len(s)
	}
	if len(b) != want {
		t.Fatalf("tamaño %d, esperaba %d", len(b), want)
	}
}

func TestEsCarretera(t *testing.T) {
	for _, h := range []string{"motorway", "trunk_link", "primary", "secondary", "tertiary"} {
		if !EsCarretera(h) {
			t.Errorf("%s debería ser carretera", h)
		}
	}
	for _, h := range []string{"residential", "service", "unclassified", "track"} {
		if EsCarretera(h) {
			t.Errorf("%s no debería ser carretera", h)
		}
	}
}
