package actualizacion

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FuentePorDefecto es la API del repositorio donde se publican las versiones.
const FuentePorDefecto = "https://api.github.com/repos/Fedeu07/cicles-merlone"

// ArchivoSumas es el archivo de cada publicación con el SHA-256 de los demás.
const ArchivoSumas = "SHA256SUMS.txt"

// TamanoMaximoPrograma limita la descarga (el programa pesa unos 15 MB).
const TamanoMaximoPrograma = 200 << 20

// NombreArchivo es el nombre del programa para cada sistema dentro de una
// publicación (lo arma .github/workflows/publicar.yml).
func NombreArchivo(so, arq string) string {
	if so == "windows" {
		return "CiclesMerlone-windows-" + arq + ".exe"
	}
	return "cicles-merlone-" + so + "-" + arq
}

// Publicacion es una versión publicada en GitHub.
type Publicacion struct {
	Version     Version
	Etiqueta    string // como está en GitHub, por ejemplo "v1.0.0"
	Notas       string // novedades (sale del CHANGELOG)
	PublicadaEn time.Time
	Archivos    map[string]string // nombre → URL de descarga
}

// Error es un problema que se le puede mostrar tal cual a quien usa el programa.
type Error struct {
	Mensaje string
	Causa   error
}

func (e *Error) Error() string {
	if e.Causa == nil {
		return e.Mensaje
	}
	return e.Mensaje + ": " + e.Causa.Error()
}

func (e *Error) Unwrap() error { return e.Causa }

func errorUsuario(causa error, formato string, args ...any) error {
	return &Error{Mensaje: fmt.Sprintf(formato, args...), Causa: causa}
}

// ultimaPublicacion consulta la última versión publicada.
func (a *Actualizador) ultimaPublicacion(ctx context.Context) (*Publicacion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(a.fuente, "/")+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "cicles-merlone/"+a.actual)

	resp, err := a.cliente.Do(req)
	if err != nil {
		return nil, errorUsuario(err, "No se pudo consultar si hay versiones nuevas. Revisá que haya conexión a internet")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, errorUsuario(nil, "Todavía no hay ninguna versión publicada")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, errorUsuario(nil, "GitHub no atiende más consultas por ahora. Probá de nuevo en un rato")
	case resp.StatusCode != http.StatusOK:
		return nil, errorUsuario(nil, "GitHub respondió con un error (%d). Probá de nuevo en un rato", resp.StatusCode)
	}

	var datos struct {
		TagName     string    `json:"tag_name"`
		Body        string    `json:"body"`
		PublishedAt time.Time `json:"published_at"`
		Draft       bool      `json:"draft"`
		Prerelease  bool      `json:"prerelease"`
		Assets      []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&datos); err != nil {
		return nil, errorUsuario(err, "La respuesta de GitHub no se entiende")
	}
	v, ok := ParsearVersion(datos.TagName)
	if !ok || datos.Draft || datos.Prerelease {
		return nil, errorUsuario(nil, "La última publicación (%q) no es una versión válida", datos.TagName)
	}
	p := &Publicacion{
		Version:     v,
		Etiqueta:    datos.TagName,
		Notas:       strings.TrimSpace(datos.Body),
		PublicadaEn: datos.PublishedAt,
		Archivos:    map[string]string{},
	}
	for _, as := range datos.Assets {
		p.Archivos[as.Name] = as.URL
	}
	return p, nil
}

// descargar trae url y la escribe en w (hasta max bytes).
func (a *Actualizador) descargar(ctx context.Context, url string, w io.Writer, max int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "cicles-merlone/"+a.actual)
	resp, err := a.cliente.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("descargando %s: respuesta %d", url, resp.StatusCode)
	}
	n, err := io.Copy(w, io.LimitReader(resp.Body, max+1))
	if err != nil {
		return err
	}
	if n > max {
		return fmt.Errorf("descargando %s: el archivo supera %d bytes", url, max)
	}
	return nil
}

// leerSumas interpreta un archivo con el formato de sha256sum
// ("<hash>  <nombre>" por línea) y devuelve el hash de nombre.
func leerSumas(r io.Reader, nombre string) ([]byte, error) {
	s := bufio.NewScanner(r)
	for s.Scan() {
		campos := strings.Fields(s.Text())
		if len(campos) != 2 || strings.TrimPrefix(campos[1], "*") != nombre {
			continue
		}
		suma, err := hex.DecodeString(campos[0])
		if err != nil || len(suma) != 32 {
			return nil, fmt.Errorf("hash inválido para %s", nombre)
		}
		return suma, nil
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("no figura " + nombre + " en " + ArchivoSumas)
}
