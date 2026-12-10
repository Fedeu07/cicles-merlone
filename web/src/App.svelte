<script lang="ts">
  import { onMount, tick } from 'svelte';
  import Actualizando from './componentes/Actualizando.svelte';
  import Avisos from './componentes/Avisos.svelte';
  import DialogoCarga from './componentes/DialogoCarga.svelte';
  import Encabezado from './componentes/Encabezado.svelte';
  import Icono from './componentes/Icono.svelte';
  import PanelConfiguracion from './componentes/PanelConfiguracion.svelte';
  import Resultados from './componentes/Resultados.svelte';
  import { CLAVE_ACTUALIZADO } from './lib/actualizacion';
  import { api, ErrorApi } from './lib/api';
  import { avisar } from './lib/avisos.svelte';
  import { buscar, indexar } from './lib/busqueda';
  import { moverSeleccion, pasoDeTecla } from './lib/navegacion';
  import { cantidad, fecha, haceCuanto, pesos, plural } from './lib/formato';
  import { PROVEEDORES, type Importacion, type Lista, type Proveedor } from './lib/tipos';

  const CLAVE_PESTANA = 'cicles-merlone:proveedor';

  let proveedor: Proveedor = $state(
    (localStorage.getItem(CLAVE_PESTANA) as Proveedor | null) === 'daniel' ? 'daniel' : 'clides',
  );
  let listas: Record<Proveedor, Lista | null> = $state({ clides: null, daniel: null });
  let errorConexion = $state('');
  let cargando = $state(true);
  let consulta = $state('');
  let seleccion = $state(-1); // resultado elegido con Enter / flechas (-1 = ninguno)
  let carga = $state<{ proveedor: Proveedor; archivo: File | null; clave: number } | null>(null);
  let configAbierta = $state(false);
  let arrastrando = $state(false);
  let programaCerrado = $state(false);
  let actualizandoA = $state<string | null>(null); // versión que se está instalando
  let buscador: HTMLInputElement | undefined = $state();

  const indices = $derived({
    clides: indexar(listas.clides?.productos ?? []),
    daniel: indexar(listas.daniel?.productos ?? []),
  });
  const resultados = $derived(buscar(indices[proveedor], consulta));
  const buscando = $derived(consulta.trim() !== '');

  // Al cambiar los resultados (otra búsqueda, otra pestaña, lista nueva) se empieza de cero.
  $effect.pre(() => {
    void resultados;
    seleccion = -1;
  });
  const conteos = $derived({
    clides: buscando && listas.clides?.importacion ? buscar(indices.clides, consulta).length : null,
    daniel: buscando && listas.daniel?.importacion ? buscar(indices.daniel, consulta).length : null,
  });
  const lista = $derived(listas[proveedor]);
  const nombre = $derived(PROVEEDORES.find((p) => p.id === proveedor)!.nombre);
  const otro = $derived(PROVEEDORES.find((p) => p.id !== proveedor)!);

  onMount(() => {
    recargar();
    buscador?.focus();
    // Si la página se recargó después de actualizar, se avisa.
    const actualizado = sessionStorage.getItem(CLAVE_ACTUALIZADO);
    if (actualizado) {
      sessionStorage.removeItem(CLAVE_ACTUALIZADO);
      avisar(`Listo: el programa se actualizó a la versión ${actualizado}`, 'ok', 6000);
    }
  });

  async function recargar(soloEste?: Proveedor) {
    try {
      const ids = soloEste ? [soloEste] : PROVEEDORES.map((p) => p.id);
      const res = await Promise.all(ids.map((id) => api.lista(id)));
      res.forEach((l) => (listas[l.proveedor] = l));
      errorConexion = '';
    } catch (e) {
      errorConexion = e instanceof ErrorApi ? e.message : String(e);
    } finally {
      cargando = false;
    }
  }

  function cambiarProveedor(p: Proveedor) {
    proveedor = p;
    localStorage.setItem(CLAVE_PESTANA, p);
    window.scrollTo({ top: 0 });
  }

  function abrirCarga(archivo: File | null = null, p: Proveedor = proveedor) {
    configAbierta = false;
    carga = { proveedor: p, archivo, clave: Date.now() };
  }

  async function alCargar(imp: Importacion) {
    const p = carga!.proveedor;
    carga = null;
    await recargar(p);
    cambiarProveedor(p);
    avisar(
      `Lista de ${PROVEEDORES.find((x) => x.id === p)!.nombre} actualizada: ${plural(imp.resumen.productos, 'producto', 'productos')}`,
    );
    await tick();
    buscador?.focus();
  }

  async function copiar(texto: string, valor: number) {
    try {
      await navigator.clipboard.writeText(texto);
      avisar(`Copiado: ${pesos(valor)}`);
    } catch {
      avisar('No se pudo copiar', 'error');
    }
  }

  function limpiarBusqueda() {
    consulta = '';
    buscador?.focus();
    window.scrollTo({ top: 0 });
  }

  // Enter en el buscador va bajando por los resultados (como "Buscar siguiente" en Excel).
  function alTeclearBuscador(e: KeyboardEvent) {
    const paso = pasoDeTecla(e);
    if (paso === 0 || resultados.length === 0) return;
    e.preventDefault();
    seleccion = moverSeleccion(seleccion, resultados.length, paso);
  }

  function alTeclear(e: KeyboardEvent) {
    if (carga || configAbierta || programaCerrado || actualizandoA) return;
    const enCampo = e.target instanceof HTMLElement && e.target.closest('input, select, textarea');
    if (e.key === 'Escape') {
      limpiarBusqueda();
      return;
    }
    // Enter y flechas recorren los resultados también fuera del buscador (salvo sobre un botón).
    if (!enCampo && !(e.target instanceof HTMLElement && e.target.closest('button, a, summary'))) {
      alTeclearBuscador(e);
      if (e.defaultPrevented) return;
    }
    // Al empezar a escribir en cualquier lado, se escribe en el buscador.
    if (!enCampo && !e.ctrlKey && !e.metaKey && !e.altKey && (e.key.length === 1 || e.key === 'Backspace')) {
      if (e.key === '/') e.preventDefault();
      buscador?.focus();
    }
  }

  // Arrastrar un Excel a cualquier parte de la ventana.
  let profundidad = 0;
  function tieneArchivos(e: DragEvent) {
    return Array.from(e.dataTransfer?.types ?? []).includes('Files');
  }
</script>

<svelte:window
  onkeydown={alTeclear}
  ondragenter={(e) => {
    if (!tieneArchivos(e) || carga || programaCerrado) return;
    profundidad++;
    arrastrando = true;
  }}
  ondragleave={() => {
    if (--profundidad <= 0) ((profundidad = 0), (arrastrando = false));
  }}
  ondragover={(e) => {
    if (tieneArchivos(e)) e.preventDefault();
  }}
  ondrop={(e) => {
    e.preventDefault();
    profundidad = 0;
    arrastrando = false;
    const f = e.dataTransfer?.files?.[0];
    if (f && !carga && !programaCerrado) abrirCarga(f);
  }}
/>

{#if programaCerrado}
  <main class="cerrado">
    <img src="/logo.png" alt="Cicles Merlone" width="120" height="120" />
    <h1>El programa se cerró</h1>
    <p>Ya podés cerrar esta pestaña. Para volver a usarlo, abrilo desde su ícono.</p>
  </main>
{:else}
  <Encabezado
    {proveedor}
    {conteos}
    onCambiar={cambiarProveedor}
    onCargar={() => abrirCarga()}
    onConfigurar={() => (configAbierta = true)}
  />

  <main class="contenido">
    <div class="buscador">
      <span class="lupa"><Icono nombre="buscar" tamano={22} /></span>
      <input
        bind:this={buscador}
        bind:value={consulta}
        onkeydown={alTeclearBuscador}
        type="search"
        placeholder="Buscar en {nombre}… (ej: cámara 29 válvula)"
        aria-label="Buscar productos"
        autocomplete="off"
        spellcheck="false"
      />
      {#if consulta}
        <button class="limpiar" onclick={limpiarBusqueda} aria-label="Borrar búsqueda" title="Borrar (Esc)">
          <Icono nombre="cerrar" tamano={18} />
        </button>
      {/if}
    </div>

    {#if errorConexion}
      <div class="vacio" role="alert">
        <span class="vacio-icono alerta"><Icono nombre="alerta" tamano={30} /></span>
        <h2>No se pudo conectar con el programa</h2>
        <p>{errorConexion}</p>
        <button class="boton primario" onclick={() => recargar()}>Reintentar</button>
      </div>
    {:else if cargando}
      <div class="vacio"><p>Cargando…</p></div>
    {:else if !lista?.importacion}
      <div class="vacio">
        <span class="vacio-icono"><Icono nombre="planilla" tamano={34} /></span>
        <h2>Todavía no hay una lista de {nombre}</h2>
        <p>Cargá el Excel que manda el proveedor. También podés arrastrarlo a esta ventana.</p>
        <button class="boton primario" onclick={() => abrirCarga()}>
          <Icono nombre="subir" tamano={18} /> Cargar lista de {nombre}
        </button>
      </div>
    {:else}
      <div class="info">
        <span>
          <strong>
            {lista.importacion.fecha_lista
              ? `Lista del ${fecha(lista.importacion.fecha_lista)}`
              : 'Lista sin fecha'}
          </strong>
          · {plural(lista.importacion.resumen.productos, 'producto', 'productos')} · cargada {haceCuanto(
            lista.importacion.importada_en,
          )}
        </span>
        {#if seleccion >= 0}
          <span class="cuantos" data-testid="posicion-seleccion">
            {cantidad(seleccion + 1)} de {cantidad(resultados.length)}
            <span class="ayuda">· Enter: siguiente · Shift+Enter: anterior</span>
          </span>
        {:else if buscando}
          <span class="cuantos">
            <span data-testid="cantidad-resultados">
              {plural(resultados.length, 'resultado', 'resultados')}
            </span>
            {#if resultados.length > 1}<span class="ayuda">· Enter para ir bajando</span>{/if}
          </span>
        {/if}
      </div>

      {#if resultados.length === 0}
        <div class="vacio">
          <span class="vacio-icono"><Icono nombre="buscar" tamano={30} /></span>
          <h2>No se encontró “{consulta.trim()}” en {nombre}</h2>
          <p>Probá con menos palabras o con otra forma de escribirlo.</p>
          {#if conteos[otro.id]}
            <button class="boton" onclick={() => cambiarProveedor(otro.id)}>
              Ver {plural(conteos[otro.id]!, 'resultado', 'resultados')} en {otro.nombre}
            </button>
          {/if}
        </div>
      {:else}
        <Resultados
          productos={resultados}
          {consulta}
          {seleccion}
          recargos={lista.recargos}
          mostrarCosto={lista.mostrar_costo}
          onCopiar={copiar}
        />
      {/if}
    {/if}
  </main>

  {#if arrastrando}
    <div class="soltar" aria-hidden="true">
      <div>
        <Icono nombre="planilla" tamano={40} />
        <strong>Soltá el archivo para cargar la lista de {nombre}</strong>
      </div>
    </div>
  {/if}

  {#if carga}
    {#key carga.clave}
      <DialogoCarga
        proveedor={carga.proveedor}
        archivoInicial={carga.archivo}
        onCerrar={() => (carga = null)}
        onCargada={alCargar}
        onCambiarProveedor={(p, f) => abrirCarga(f, p)}
      />
    {/key}
  {/if}

  {#if configAbierta}
    <PanelConfiguracion
      {listas}
      onCerrar={() => (configAbierta = false)}
      onGuardada={() => recargar()}
      onRestaurada={async (p) => {
        await recargar(p);
        avisar(`Se volvió a la lista anterior de ${PROVEEDORES.find((x) => x.id === p)!.nombre}`);
      }}
      onProgramaCerrado={() => {
        configAbierta = false;
        programaCerrado = true;
      }}
      onActualizar={(v) => {
        configAbierta = false;
        actualizandoA = v;
      }}
    />
  {/if}

  {#if actualizandoA}
    <Actualizando
      version={actualizandoA}
      onFallo={(mensaje) => {
        actualizandoA = null;
        avisar(mensaje, 'error', 10000);
      }}
    />
  {/if}
{/if}

<Avisos />

<p class="solo-lectores" aria-live="polite">
  {buscando ? `${cantidad(resultados.length)} resultados` : ''}
</p>

<style>
  .contenido {
    max-width: 1180px;
    margin: 0 auto;
    padding: 1.25rem 1.25rem 4rem;
  }

  .buscador {
    position: relative;
    margin-bottom: 0.9rem;
  }

  .buscador input {
    width: 100%;
    height: 58px;
    padding: 0 3.2rem 0 3.3rem;
    border: 1px solid var(--borde-fuerte);
    border-radius: 14px;
    background: var(--superficie);
    font-size: 18px;
    box-shadow: var(--sombra);
    transition:
      border-color 0.15s,
      box-shadow 0.15s;
  }

  .buscador input::placeholder {
    color: var(--texto-tenue);
  }

  .buscador input:focus {
    outline: none;
    border-color: var(--azul);
    box-shadow:
      0 0 0 4px color-mix(in srgb, var(--azul) 18%, transparent),
      var(--sombra);
  }

  .buscador input::-webkit-search-cancel-button {
    display: none;
  }

  .lupa {
    position: absolute;
    left: 1.1rem;
    top: 50%;
    transform: translateY(-50%);
    color: var(--azul);
    display: flex;
    pointer-events: none;
  }

  .limpiar {
    position: absolute;
    right: 0.7rem;
    top: 50%;
    transform: translateY(-50%);
    display: flex;
    padding: 0.4rem;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--texto-suave);
  }

  .limpiar:hover {
    background: var(--fondo);
    color: var(--texto);
  }

  .info {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.5rem;
    margin: 0 0.2rem 0.7rem;
    font-size: 13.5px;
    color: var(--texto-suave);
  }

  .info strong {
    color: var(--texto);
    font-weight: 600;
  }

  .cuantos {
    font-weight: 600;
    color: var(--naranja-texto);
  }

  .ayuda {
    font-weight: 400;
    color: var(--texto-tenue);
  }

  .vacio {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 3.5rem 1.5rem;
    border: 1px solid var(--borde);
    border-radius: var(--radio);
    background: var(--superficie);
    text-align: center;
    box-shadow: var(--sombra);
  }

  .vacio-icono {
    display: flex;
    padding: 0.9rem;
    border-radius: 50%;
    background: var(--azul-suave);
    color: var(--azul);
  }

  .vacio-icono.alerta {
    background: var(--naranja-suave);
    color: var(--naranja-texto);
  }

  .vacio h2 {
    margin: 1rem 0 0.3rem;
    font-family: var(--fuente-marca);
    font-weight: 500;
    font-size: 1.35rem;
    color: var(--azul-texto);
  }

  .vacio p {
    margin: 0 0 1.25rem;
    max-width: 440px;
    color: var(--texto-suave);
  }

  .soltar {
    position: fixed;
    inset: 0;
    z-index: 40;
    display: grid;
    place-items: center;
    padding: 2rem;
    background: rgb(5 157 215 / 0.12);
    backdrop-filter: blur(2px);
    pointer-events: none;
  }

  .soltar div {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.8rem;
    padding: 2.5rem 3rem;
    border: 3px dashed var(--azul);
    border-radius: 20px;
    background: var(--superficie);
    color: var(--azul-texto);
    font-size: 1.1rem;
    box-shadow: var(--sombra-alta);
  }

  .cerrado {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    padding: 2rem;
    text-align: center;
  }

  .cerrado h1 {
    margin: 1.5rem 0 0.4rem;
    font-family: var(--fuente-marca);
    font-weight: 500;
    color: var(--azul-texto);
  }

  .cerrado p {
    color: var(--texto-suave);
  }
</style>
