// Package app arma y arranca el programa: carpeta de datos, registro de
// eventos, base de datos, respaldos, servidor y navegador.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/actualizacion"
	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/importacion"
	"github.com/Fedeu07/cicles-merlone/internal/servidor"
)

// PuertoPorDefecto es el puerto local donde escucha el programa.
const PuertoPorDefecto = 8423

// TamanoMaximoRegistro es el tamaño a partir del cual se rota el archivo de registro.
const TamanoMaximoRegistro = 5 << 20

// Opciones de arranque.
type Opciones struct {
	CarpetaDatos   string
	Puerto         int                    // 0 = cualquiera libre (pruebas)
	Interfaz       fs.FS                  // archivos de la interfaz compilada
	Version        string                 //
	AbrirNavegador func(url string) error // nil = no abrir
	Consola        io.Writer              // además del archivo de registro (nil = ninguna)
	AlEstarListo   func(url string)       // se llama con la dirección cuando ya atiende

	// Actualizaciones. Sin Ejecutable el programa no se actualiza solo.
	Ejecutable         string   // ruta del programa en uso
	FuenteVersiones    string   // API donde se publican las versiones ("" = GitHub)
	ArgumentosReinicio []string // argumentos para arrancar la versión nueva
	// Reinicio indica que el programa lo arrancó una actualización: espera a
	// que el puerto se libere en vez de buscar otra instancia abierta.
	Reinicio bool
}

// ErrPuertoOcupado indica que otro programa (no este) usa el puerto.
var ErrPuertoOcupado = errors.New("puerto ocupado")

// EsperaPuerto es cuánto espera un reinicio a que se libere el puerto.
const EsperaPuerto = 30 * time.Second

// Ejecutar arranca el programa y espera hasta que ctx se cancele o el usuario
// lo cierre desde la interfaz.
//
// Si ya hay otra instancia abierta en el mismo puerto, solo abre el navegador
// y termina sin error.
//
// Si el usuario pide actualizar, al cerrar instala la versión nueva y la
// arranca (o vuelve a la anterior si la nueva no funciona).
func Ejecutar(ctx context.Context, o Opciones) error {
	if err := os.MkdirAll(o.CarpetaDatos, 0o755); err != nil {
		return fmt.Errorf("creando carpeta de datos %s: %w", o.CarpetaDatos, err)
	}
	log, cerrarRegistro, err := abrirRegistro(filepath.Join(o.CarpetaDatos, "registros"), o.Consola)
	if err != nil {
		return err
	}
	defer cerrarRegistro()

	var act *actualizacion.Actualizador
	if o.Ejecutable != "" {
		act = actualizacion.Nuevo(actualizacion.Opciones{
			Actual: o.Version, Fuente: o.FuenteVersiones, Ejecutable: o.Ejecutable, Log: log,
		})
	}
	pendiente, url, err := servir(ctx, o, log, act)
	if err != nil || pendiente == nil {
		return err
	}

	// El usuario pidió actualizar: el servidor y la base ya están cerrados.
	log.Info("instalando versión nueva", "version", pendiente.Version)
	err = act.Instalar(context.Background(), pendiente, actualizacion.Reinicio{
		Argumentos: o.ArgumentosReinicio,
		URLSalud:   url + "api/salud",
	})
	if errors.Is(err, actualizacion.ErrRevertida) {
		log.Error("no se pudo actualizar; sigue la versión anterior", "error", err)
		return nil
	}
	if err != nil {
		log.Error("no se pudo actualizar ni volver a la versión anterior", "error", err)
		return fmt.Errorf("no se pudo actualizar el programa: %w", err)
	}
	return nil
}

// servir atiende la interfaz hasta que se cierra el programa. Si el usuario
// pidió actualizar, devuelve la versión nueva ya descargada.
func servir(ctx context.Context, o Opciones, log *slog.Logger, act *actualizacion.Actualizador) (*actualizacion.Preparada, string, error) {
	direccion := fmt.Sprintf("127.0.0.1:%d", o.Puerto)
	if o.Puerto != 0 && !o.Reinicio && instanciaAbierta(direccion) {
		log.Info("el programa ya estaba abierto: se abre otra pestaña", "direccion", direccion)
		abrirNavegador(o, log, "http://"+direccion+"/")
		return nil, "", nil
	}

	ln, err := escuchar(ctx, direccion, o.Reinicio)
	if err != nil {
		log.Error("no se pudo usar el puerto", "direccion", direccion, "error", err)
		return nil, "", fmt.Errorf("%w: el puerto %d está ocupado por otro programa: %v", ErrPuertoOcupado, o.Puerto, err)
	}
	url := "http://" + ln.Addr().String() + "/"

	alm, err := almacen.Abrir(ctx, o.CarpetaDatos)
	if err != nil {
		ln.Close()
		log.Error("no se pudo abrir la base de datos", "error", err)
		return nil, "", err
	}
	defer alm.Cerrar()

	respaldar := func() {
		if ruta, err := alm.RespaldoPeriodico(ctx, filepath.Join(o.CarpetaDatos, "respaldos"), time.Now()); err != nil {
			log.Error("no se pudo hacer el respaldo", "error", err)
		} else if ruta != "" {
			log.Info("respaldo hecho", "archivo", ruta)
		}
	}
	respaldar()

	ctx, cancelar := context.WithCancel(ctx)
	defer cancelar()

	var pendiente atomic.Pointer[actualizacion.Preparada]
	opServidor := servidor.Opciones{
		Almacen:      alm,
		Importacion:  importacion.Nuevo(alm, filepath.Join(o.CarpetaDatos, "originales"), log),
		Version:      o.Version,
		CarpetaDatos: o.CarpetaDatos,
		Interfaz:     o.Interfaz,
		AlCerrar:     cancelar,
		Log:          log,
		Instancia:    nuevaInstancia(),
	}
	if act != nil {
		opServidor.Actualizador = act
		opServidor.AlActualizar = func(p *actualizacion.Preparada) {
			pendiente.Store(p)
			cancelar()
		}
	}
	srv := &http.Server{
		Handler:           servidor.Nuevo(opServidor),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errServidor := make(chan error, 1)
	go func() { errServidor <- srv.Serve(ln) }()
	log.Info("programa iniciado", "version", o.Version, "url", url, "datos", o.CarpetaDatos)

	if o.AlEstarListo != nil {
		o.AlEstarListo(url)
	}
	if !o.Reinicio {
		abrirNavegador(o, log, url)
	}

	cadaHora := time.NewTicker(time.Hour)
	defer cadaHora.Stop()
	for {
		select {
		case <-cadaHora.C:
			respaldar()
		case err := <-errServidor:
			if !errors.Is(err, http.ErrServerClosed) {
				log.Error("el servidor se detuvo", "error", err)
				return nil, url, err
			}
			return nil, url, nil
		case <-ctx.Done():
			log.Info("cerrando el programa")
			apagar, cancelarApagado := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancelarApagado()
			err := srv.Shutdown(apagar)
			return pendiente.Load(), url, err
		}
	}
}

// escuchar abre el puerto. Al reiniciarse después de una actualización, el
// programa anterior puede tardar un poco en soltarlo: se reintenta un rato.
func escuchar(ctx context.Context, direccion string, reintentar bool) (net.Listener, error) {
	limite := time.Now().Add(EsperaPuerto)
	for {
		ln, err := net.Listen("tcp", direccion)
		if err == nil || !reintentar || time.Now().After(limite) {
			return ln, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(300 * time.Millisecond):
		}
	}
}

// nuevaInstancia identifica cada arranque del programa.
func nuevaInstancia() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func abrirNavegador(o Opciones, log *slog.Logger, url string) {
	if o.AbrirNavegador == nil {
		return
	}
	if err := o.AbrirNavegador(url); err != nil {
		log.Error("no se pudo abrir el navegador", "url", url, "error", err)
	}
}

// instanciaAbierta indica si en esa dirección ya está corriendo este programa.
func instanciaAbierta(direccion string) bool {
	cliente := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := cliente.Get("http://" + direccion + "/api/salud")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var r struct {
		App string `json:"app"`
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&r) == nil && r.App == servidor.NombreApp
}

// abrirRegistro abre el archivo de registro (rotándolo si es muy grande).
func abrirRegistro(dir string, consola io.Writer) (*slog.Logger, func(), error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}
	ruta := filepath.Join(dir, "cicles-merlone.log")
	if info, err := os.Stat(ruta); err == nil && info.Size() > TamanoMaximoRegistro {
		os.Rename(ruta, ruta+".1")
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("abriendo registro: %w", err)
	}
	var w io.Writer = f
	if consola != nil {
		w = io.MultiWriter(f, consola)
	}
	return slog.New(slog.NewTextHandler(w, nil)), func() { f.Close() }, nil
}
