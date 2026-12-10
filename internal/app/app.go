// Package app arma y arranca el programa: carpeta de datos, registro de
// eventos, base de datos, respaldos, servidor y navegador.
package app

import (
	"context"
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
	"time"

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
	AlEstarListo   func(url string)       // opcional, para pruebas
}

// Ejecutar arranca el programa y espera hasta que ctx se cancele o el usuario
// lo cierre desde la interfaz.
//
// Si ya hay otra instancia abierta en el mismo puerto, solo abre el navegador
// y termina sin error.
func Ejecutar(ctx context.Context, o Opciones) error {
	if err := os.MkdirAll(o.CarpetaDatos, 0o755); err != nil {
		return fmt.Errorf("creando carpeta de datos %s: %w", o.CarpetaDatos, err)
	}
	log, cerrarRegistro, err := abrirRegistro(filepath.Join(o.CarpetaDatos, "registros"), o.Consola)
	if err != nil {
		return err
	}
	defer cerrarRegistro()

	direccion := fmt.Sprintf("127.0.0.1:%d", o.Puerto)
	if o.Puerto != 0 && instanciaAbierta(direccion) {
		log.Info("el programa ya estaba abierto: se abre otra pestaña", "direccion", direccion)
		abrirNavegador(o, log, "http://"+direccion+"/")
		return nil
	}

	ln, err := net.Listen("tcp", direccion)
	if err != nil {
		log.Error("no se pudo usar el puerto", "direccion", direccion, "error", err)
		return fmt.Errorf("el puerto %d está ocupado por otro programa: %w", o.Puerto, err)
	}
	url := "http://" + ln.Addr().String() + "/"

	alm, err := almacen.Abrir(ctx, o.CarpetaDatos)
	if err != nil {
		ln.Close()
		log.Error("no se pudo abrir la base de datos", "error", err)
		return err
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

	srv := &http.Server{
		Handler: servidor.Nuevo(servidor.Opciones{
			Almacen:      alm,
			Importacion:  importacion.Nuevo(alm, filepath.Join(o.CarpetaDatos, "originales"), log),
			Version:      o.Version,
			CarpetaDatos: o.CarpetaDatos,
			Interfaz:     o.Interfaz,
			AlCerrar:     cancelar,
			Log:          log,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errServidor := make(chan error, 1)
	go func() { errServidor <- srv.Serve(ln) }()
	log.Info("programa iniciado", "version", o.Version, "url", url, "datos", o.CarpetaDatos)

	if o.AlEstarListo != nil {
		o.AlEstarListo(url)
	}
	abrirNavegador(o, log, url)

	cadaHora := time.NewTicker(time.Hour)
	defer cadaHora.Stop()
	for {
		select {
		case <-cadaHora.C:
			respaldar()
		case err := <-errServidor:
			if !errors.Is(err, http.ErrServerClosed) {
				log.Error("el servidor se detuvo", "error", err)
				return err
			}
			return nil
		case <-ctx.Done():
			log.Info("cerrando el programa")
			apagar, cancelarApagado := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancelarApagado()
			return srv.Shutdown(apagar)
		}
	}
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
