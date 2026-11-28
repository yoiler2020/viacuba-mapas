package lugares

import (
	"testing"

	"github.com/yoiler2020/viacuba-mapas/internal/grafo"
)

func TestTipoDeEtiquetas(t *testing.T) {
	casos := []struct {
		tags map[string]string
		tipo string
	}{
		{map[string]string{"shop": "car_repair"}, "mecanico"},
		{map[string]string{"shop": "tyres"}, "ponchera"},
		{map[string]string{"amenity": "fuel", "brand": "Cupet"}, "servicentro"},
		{map[string]string{"amenity": "charging_station"}, "carga"},
		{map[string]string{"shop": "car_repair", "car_repair": "electrical"}, "electricista-carros"},
		{map[string]string{"shop": "car_repair", "car_repair": "bodywork"}, "chapista"},
		{map[string]string{"shop": "car_parts"}, "piezas"},
		{map[string]string{"shop": "bakery"}, ""},
		{map[string]string{"highway": "residential"}, ""},
	}
	for _, c := range casos {
		if got := TipoDeEtiquetas(c.tags); got != c.tipo {
			t.Errorf("%v: %q, quería %q", c.tags, got, c.tipo)
		}
	}
}

func TestCentro(t *testing.T) {
	coords := map[int64]grafo.Nodo{1: {Lat: 23, Lon: -82}, 2: {Lat: 23.002, Lon: -82}, 3: {Lat: 23.002, Lon: -82.002}, 4: {Lat: 23, Lon: -82.002}}
	c, ok := Centro([]int64{1, 2, 3, 4, 1}, coords)
	if !ok || c.Lat < 23.0009 || c.Lat > 23.0011 || c.Lon > -82.0009 || c.Lon < -82.0011 {
		t.Fatalf("centro mal: %+v", c)
	}
	if _, ok := Centro([]int64{9}, coords); ok {
		t.Fatal("sin puntos no hay centro")
	}
}

func TestNombre(t *testing.T) {
	if nombreDe(map[string]string{"brand": "Cupet", "name": "Servicentro 23 y M"}) != "Servicentro 23 y M" {
		t.Fatal("el nombre manda sobre la marca")
	}
	if telDe(map[string]string{"contact:phone": "+53 7 1234567"}) != "+53 7 1234567" {
		t.Fatal("teléfono de contact:phone")
	}
}
