// Package grafo arma la red de calles para calcular rutas en el teléfono, sin conexión.
//
// Sale de OpenStreetMap: solo las vías por donde puede ir un carro, dentro de un rectángulo, con su sentido
// (calles de una sola vía), su velocidad aproximada y su nombre. Se guarda en un archivo binario compacto
// que la app lee de una vez (formato PLR1, ver Escribir).
package grafo

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"
	"sort"
	"strings"
)

// Velocidad aproximada (km/h) por tipo de vía. Lo que no está aquí no es para carros.
var Velocidades = map[string]uint8{
	"motorway": 80, "motorway_link": 45, "trunk": 70, "trunk_link": 40,
	"primary": 50, "primary_link": 35, "secondary": 45, "secondary_link": 30,
	"tertiary": 40, "tertiary_link": 30, "unclassified": 30, "residential": 25,
	"living_street": 10, "service": 15, "road": 25, "track": 10,
}

type Nodo struct{ Lat, Lon float64 }

// EsCarretera: los tipos de vía que van en la red de toda Cuba (sin calles de barrio), para viajar entre provincias.
func EsCarretera(highway string) bool {
	switch strings.TrimSuffix(highway, "_link") {
	case "motorway", "trunk", "primary", "secondary", "tertiary":
		return true
	}
	return false
}

// Via es un camino de OSM ya filtrado.
type Via struct {
	Nodos  []int64 // ids de OSM en orden
	Nombre string
	Vel    uint8
	Sentido int8 // 0 = dos sentidos, 1 = solo hacia adelante, -1 = solo hacia atrás
}

// Caja es el rectángulo de la zona (como en preparar-mapa.sh).
type Caja struct{ Oeste, Sur, Este, Norte float64 }

func (c Caja) Dentro(n Nodo) bool { return n.Lat >= c.Sur && n.Lat <= c.Norte && n.Lon >= c.Oeste && n.Lon <= c.Este }

// ViaDeEtiquetas decide si un camino de OSM es para carros y cómo. ok=false si no lo es.
func ViaDeEtiquetas(t map[string]string) (vel uint8, sentido int8, nombre string, ok bool) {
	vel, ok = Velocidades[t["highway"]]
	if !ok || t["area"] == "yes" {
		return 0, 0, "", false
	}
	for _, k := range []string{"access", "motor_vehicle", "motorcar", "vehicle"} {
		if v := t[k]; v == "no" || v == "private" {
			return 0, 0, "", false
		}
	}
	if s := t["maxspeed"]; s != "" {
		var n int
		for _, ch := range s {
			if ch < '0' || ch > '9' {
				break
			}
			n = n*10 + int(ch-'0')
		}
		if n >= 5 && n <= 120 && uint8(n) < vel+20 {
			vel = uint8(n)
		}
	}
	switch t["oneway"] {
	case "yes", "1", "true":
		sentido = 1
	case "-1", "reverse":
		sentido = -1
	default:
		if t["junction"] == "roundabout" || t["junction"] == "circular" || t["highway"] == "motorway" {
			sentido = 1
		}
	}
	nombre = strings.TrimSpace(t["name"])
	if nombre == "" {
		nombre = strings.TrimSpace(t["ref"])
	}
	return vel, sentido, nombre, true
}

type Arista struct {
	A, B   int32
	Dm     int32 // decímetros
	Nombre int32
	Vel    uint8
}

// Grafo listo para escribir: nodos numerados desde 0 y aristas dirigidas agrupadas por nodo de salida.
type Grafo struct {
	Nodos   []Nodo
	Inicio  []int32 // Inicio[i]..Inicio[i+1] son las aristas que salen de i
	Aristas []Arista
	Nombres []string // Nombres[0] = ""
}

func Distancia(a, b Nodo) float64 {
	const R = 6371000.0
	la1, la2 := a.Lat*math.Pi/180, b.Lat*math.Pi/180
	dla, dlo := la2-la1, (b.Lon-a.Lon)*math.Pi/180
	h := math.Sin(dla/2)*math.Sin(dla/2) + math.Cos(la1)*math.Cos(la2)*math.Sin(dlo/2)*math.Sin(dlo/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

// Armar hace el grafo con las vías y los nodos (de OSM) que caen en la caja. Se queda con la parte
// conectada más grande, para que una ruta no empiece en una calle suelta sin salida.
func Armar(vias []Via, nodos map[int64]Nodo, caja Caja) *Grafo {
	idx := map[int64]int32{}
	g := &Grafo{Nombres: []string{""}}
	nombres := map[string]int32{"": 0}
	num := func(id int64) (int32, bool) {
		n, ok := nodos[id]
		if !ok || !caja.Dentro(n) {
			return 0, false
		}
		if i, ok := idx[id]; ok {
			return i, true
		}
		i := int32(len(g.Nodos))
		idx[id] = i
		g.Nodos = append(g.Nodos, n)
		return i, true
	}
	var aristas []Arista
	for _, v := range vias {
		ni, ok := nombres[v.Nombre]
		if !ok {
			ni = int32(len(g.Nombres))
			nombres[v.Nombre] = ni
			g.Nombres = append(g.Nombres, v.Nombre)
		}
		for k := 0; k+1 < len(v.Nodos); k++ {
			a, okA := num(v.Nodos[k])
			b, okB := num(v.Nodos[k+1])
			if !okA || !okB || a == b {
				continue
			}
			dm := int32(math.Round(Distancia(g.Nodos[a], g.Nodos[b]) * 10))
			if dm < 1 {
				dm = 1
			}
			if v.Sentido >= 0 {
				aristas = append(aristas, Arista{a, b, dm, ni, v.Vel})
			}
			if v.Sentido <= 0 {
				aristas = append(aristas, Arista{b, a, dm, ni, v.Vel})
			}
		}
	}
	return compactar(g, aristas)
}

// compactar deja solo la parte conectada más grande y numera de nuevo.
func compactar(g *Grafo, aristas []Arista) *Grafo {
	padre := make([]int32, len(g.Nodos))
	for i := range padre {
		padre[i] = int32(i)
	}
	var raiz func(int32) int32
	raiz = func(x int32) int32 {
		for padre[x] != x {
			padre[x] = padre[padre[x]]
			x = padre[x]
		}
		return x
	}
	for _, e := range aristas {
		ra, rb := raiz(e.A), raiz(e.B)
		if ra != rb {
			padre[ra] = rb
		}
	}
	cuenta := map[int32]int{}
	for i := range g.Nodos {
		if len(aristas) > 0 {
			cuenta[raiz(int32(i))]++
		}
	}
	var mejor int32 = -1
	for r, n := range cuenta {
		if mejor < 0 || n > cuenta[mejor] || (n == cuenta[mejor] && r < mejor) {
			mejor = r
		}
	}
	nuevo := make([]int32, len(g.Nodos))
	out := &Grafo{Nombres: g.Nombres}
	tiene := make([]bool, len(g.Nodos))
	for _, e := range aristas {
		tiene[e.A], tiene[e.B] = true, true
	}
	for i, n := range g.Nodos {
		nuevo[i] = -1
		if tiene[i] && raiz(int32(i)) == mejor {
			nuevo[i] = int32(len(out.Nodos))
			out.Nodos = append(out.Nodos, n)
		}
	}
	for _, e := range aristas {
		if nuevo[e.A] >= 0 && nuevo[e.B] >= 0 {
			out.Aristas = append(out.Aristas, Arista{nuevo[e.A], nuevo[e.B], e.Dm, e.Nombre, e.Vel})
		}
	}
	sort.SliceStable(out.Aristas, func(i, j int) bool { return out.Aristas[i].A < out.Aristas[j].A })
	out.Inicio = make([]int32, len(out.Nodos)+1)
	for _, e := range out.Aristas {
		out.Inicio[e.A+1]++
	}
	for i := 1; i < len(out.Inicio); i++ {
		out.Inicio[i] += out.Inicio[i-1]
	}
	return out
}

// Escribir guarda el grafo en formato PLR1 (little endian):
//
//	"PLR1", nNodos int32, nAristas int32, nNombres int32
//	nodos:   nNodos × (lat×1e6 int32, lon×1e6 int32)
//	inicio:  (nNodos+1) × int32
//	aristas: nAristas × (destino int32, decímetros int32, nombre int32, km/h uint8)
//	nombres: nNombres × (largo uint16, UTF-8)
func Escribir(w io.Writer, g *Grafo) error {
	b := bufio.NewWriterSize(w, 1<<20)
	le := binary.LittleEndian
	put := func(v any) { _ = binary.Write(b, le, v) }
	b.WriteString("PLR1")
	put(int32(len(g.Nodos)))
	put(int32(len(g.Aristas)))
	put(int32(len(g.Nombres)))
	for _, n := range g.Nodos {
		put(int32(math.Round(n.Lat * 1e6)))
		put(int32(math.Round(n.Lon * 1e6)))
	}
	for _, v := range g.Inicio {
		put(v)
	}
	for _, e := range g.Aristas {
		put(e.B)
		put(e.Dm)
		put(e.Nombre)
		put(e.Vel)
	}
	for _, s := range g.Nombres {
		if len(s) > 65535 {
			s = s[:65535]
		}
		put(uint16(len(s)))
		b.WriteString(s)
	}
	return b.Flush()
}
