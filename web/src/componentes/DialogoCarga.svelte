<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ErrorApi } from '../lib/api';
  import { cantidad, fecha, fechaHora, pesos, plural, variacion } from '../lib/formato';
  import {
    PROVEEDORES,
    type Cambio,
    type Importacion,
    type Previsualizacion,
    type Proveedor,
  } from '../lib/tipos';
  import Icono from './Icono.svelte';
  import Modal from './Modal.svelte';

  let {
    proveedor,
    archivoInicial = null,
    onCerrar,
    onCargada,
    onCambiarProveedor,
  }: {
    proveedor: Proveedor;
    archivoInicial?: File | null;
    onCerrar: () => void;
    onCargada: (imp: Importacion) => void;
    onCambiarProveedor: (p: Proveedor, archivo: File) => void;
  } = $props();

  type Paso = 'elegir' | 'leyendo' | 'revisar' | 'guardando' | 'error';
  let paso = $state<Paso>('elegir');
  let archivo = $state<File | null>(null);
  let prev = $state<Previsualizacion | null>(null);
  let error = $state<ErrorApi | null>(null);
  let encima = $state(false);

  const nombre = $derived(PROVEEDORES.find((p) => p.id === proveedor)!.nombre);

  onMount(() => {
    if (archivoInicial) leer(archivoInicial);
  });

  async function leer(f: File) {
    archivo = f;
    paso = 'leyendo';
    error = null;
    try {
      prev = await api.previsualizar(proveedor, f);
      paso = 'revisar';
    } catch (e) {
      error = e instanceof ErrorApi ? e : new ErrorApi(String(e), 'desconocido', 0);
      paso = 'error';
    }
  }

  async function confirmar() {
    if (!prev) return;
    paso = 'guardando';
    try {
      onCargada(await api.confirmar(proveedor, prev.token));
    } catch (e) {
      error = e instanceof ErrorApi ? e : new ErrorApi(String(e), 'desconocido', 0);
      paso = 'error';
    }
  }

  function alElegir(e: Event) {
    const f = (e.currentTarget as HTMLInputElement).files?.[0];
    if (f) leer(f);
  }

  function alSoltar(e: DragEvent) {
    e.preventDefault();
    encima = false;
    const f = e.dataTransfer?.files?.[0];
    if (f) leer(f);
  }

  function detalleResumen(p: Previsualizacion): string {
    const r = p.resumen;
    return [
      `${cantidad(r.disponibles)} con precio`,
      r.sin_stock ? `${cantidad(r.sin_stock)} sin stock` : '',
      r.sin_precio ? `${cantidad(r.sin_precio)} sin precio` : '',
    ]
      .filter(Boolean)
      .join(' · ');
  }

  const detectado = $derived(
    error?.codigo === 'proveedor_distinto' ? (error.detalle?.detectado as Proveedor | undefined) : undefined,
  );
</script>

{#snippet listaCambios(titulo: string, total: number, cambios: Cambio[], conVariacion: boolean)}
  {#if total > 0}
    <details>
      <summary>{titulo} ({cantidad(total)})</summary>
      <ul>
        {#each cambios as c, i (i)}
          <li>
            <span class="cambio-nombre">{c.nombre}</span>
            {#if conVariacion && c.variacion !== undefined}
              <span class="cambio-valor" class:sube={c.variacion > 0} class:baja={c.variacion < 0}>
                {#if c.costo_anterior !== undefined && c.costo_nuevo !== undefined}
                  {pesos(c.costo_anterior)} → {pesos(c.costo_nuevo)} ·
                {/if}
                {variacion(c.variacion)}
              </span>
            {/if}
          </li>
        {/each}
        {#if total > cambios.length}
          <li class="mas">… y {cantidad(total - cambios.length)} más</li>
        {/if}
      </ul>
    </details>
  {/if}
{/snippet}

{#snippet pie()}
  {#if paso === 'revisar' && prev}
    <button class="boton" onclick={onCerrar}>Cancelar</button>
    <button class="boton primario" onclick={confirmar}>
      <Icono nombre="ok" tamano={18} />
      {prev.actual ? 'Reemplazar lista' : 'Cargar lista'}
    </button>
  {:else if paso === 'error'}
    <button class="boton" onclick={() => ((paso = 'elegir'), (error = null))}>Elegir otro archivo</button>
    {#if detectado && archivo}
      <button class="boton primario" onclick={() => onCambiarProveedor(detectado!, archivo!)}>
        Cargarla en {PROVEEDORES.find((p) => p.id === detectado)?.nombre}
      </button>
    {/if}
  {:else}
    <button class="boton" onclick={onCerrar} disabled={paso === 'guardando'}>Cancelar</button>
  {/if}
{/snippet}

<Modal titulo="Cargar lista de {nombre}" {onCerrar} {pie}>
  {#if paso === 'elegir'}
    <label
      class="zona"
      class:encima
      ondragover={(e) => {
        e.preventDefault();
        encima = true;
      }}
      ondragleave={() => (encima = false)}
      ondrop={alSoltar}
    >
      <span class="zona-icono"><Icono nombre="planilla" tamano={34} /></span>
      <strong>Elegí el Excel de {nombre}</strong>
      <span>o arrastralo y soltalo acá</span>
      <span class="zona-nota">Se reemplaza la lista completa. Antes de guardar vas a ver qué cambió.</span>
      <input type="file" accept=".xlsx,.xlsm" onchange={alElegir} data-testid="elegir-archivo" />
    </label>
  {:else if paso === 'leyendo' || paso === 'guardando'}
    <div class="espera" role="status">
      <span class="ruedita" aria-hidden="true"></span>
      {paso === 'leyendo' ? `Leyendo ${archivo?.name ?? 'el archivo'}…` : 'Guardando la lista…'}
    </div>
  {:else if paso === 'error' && error}
    <div class="error" role="alert">
      <Icono nombre="alerta" tamano={28} />
      <div>
        <strong>{error.message}</strong>
        {#if archivo}<p>Archivo: {archivo.name}</p>{/if}
      </div>
    </div>
  {:else if paso === 'revisar' && prev}
    {@const d = prev.diferencias}
    <div class="archivo">
      <Icono nombre="planilla" tamano={20} />
      <div>
        <div class="archivo-nombre">{prev.archivo}</div>
        <div class="archivo-datos">
          {prev.fecha_lista ? `Lista del ${fecha(prev.fecha_lista)}` : 'Sin fecha en la lista'} · hoja “{prev.hoja}”
        </div>
      </div>
    </div>

    <div class="tarjetas">
      <div class="tarjeta principal">
        <span class="numero">{cantidad(prev.resumen.productos)}</span>
        <span class="rotulo">productos</span>
        <span class="nota">{detalleResumen(prev)}</span>
      </div>
      {#if d.hay_anterior}
        <div class="tarjeta sube">
          <span class="numero"><Icono nombre="sube" tamano={18} />{cantidad(d.subieron)}</span>
          <span class="rotulo">subieron</span>
        </div>
        <div class="tarjeta baja">
          <span class="numero"><Icono nombre="baja" tamano={18} />{cantidad(d.bajaron)}</span>
          <span class="rotulo">bajaron</span>
        </div>
        <div class="tarjeta">
          <span class="numero"><Icono nombre="mas" tamano={18} />{cantidad(d.nuevos)}</span>
          <span class="rotulo">{d.nuevos === 1 ? 'nuevo' : 'nuevos'}</span>
        </div>
        <div class="tarjeta">
          <span class="numero"><Icono nombre="menos" tamano={18} />{cantidad(d.eliminados)}</span>
          <span class="rotulo">ya no están</span>
        </div>
      {/if}
    </div>

    {#if prev.advertencias.length > 0}
      <div class="advertencias" role="alert">
        <Icono nombre="alerta" tamano={20} />
        <ul>
          {#each prev.advertencias as a, i (i)}<li>{a}</li>{/each}
        </ul>
      </div>
    {/if}

    {#if d.hay_anterior}
      <div class="detalles">
        {@render listaCambios('Subieron', d.subieron, d.ejemplos_subieron, true)}
        {@render listaCambios('Bajaron', d.bajaron, d.ejemplos_bajaron, true)}
        {@render listaCambios('Nuevos', d.nuevos, d.ejemplos_nuevos, false)}
        {@render listaCambios('Ya no están', d.eliminados, d.ejemplos_eliminados, false)}
      </div>
    {/if}

    <p class="reemplaza">
      {#if prev.actual}
        <Icono nombre="info" tamano={16} />
        Va a reemplazar la lista {prev.actual.fecha_lista
          ? `del ${fecha(prev.actual.fecha_lista)}`
          : 'actual'}
        (cargada el {fechaHora(prev.actual.importada_en)}, {plural(
          prev.actual.resumen.productos,
          'producto',
          'productos',
        )}). Si te equivocás, podés volver a ella desde Configuración.
      {:else}
        <Icono nombre="info" tamano={16} />
        Es la primera lista de {nombre} que se carga.
      {/if}
    </p>
  {/if}
</Modal>

<style>
  .zona {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.3rem;
    padding: 2.5rem 1.5rem;
    border: 2px dashed var(--azul-borde);
    border-radius: var(--radio);
    background: var(--azul-suave);
    text-align: center;
    cursor: pointer;
    transition:
      border-color 0.15s,
      background 0.15s;
  }

  .zona:hover,
  .zona.encima {
    border-color: var(--azul);
    background: #dff1fb;
  }

  .zona:focus-within {
    outline: 3px solid color-mix(in srgb, var(--azul) 45%, transparent);
  }

  .zona input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }

  .zona .zona-icono {
    color: var(--azul);
    margin-bottom: 0.4rem;
  }

  .zona strong {
    font-size: 1.05rem;
    color: var(--azul-texto);
  }

  .zona span {
    color: var(--texto-suave);
  }

  .zona-nota {
    margin-top: 0.8rem;
    font-size: 13px;
  }

  .espera {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    padding: 2.5rem 1rem;
    color: var(--texto-suave);
  }

  .ruedita {
    width: 22px;
    height: 22px;
    border: 3px solid var(--azul-borde);
    border-top-color: var(--azul);
    border-radius: 50%;
    animation: girar 0.8s linear infinite;
  }

  @keyframes girar {
    to {
      transform: rotate(360deg);
    }
  }

  .error {
    display: flex;
    gap: 0.9rem;
    padding: 1rem 1.1rem;
    border-radius: var(--radio);
    background: var(--naranja-suave);
    border: 1px solid var(--naranja-borde);
    color: var(--naranja-texto);
  }

  .error strong {
    color: var(--texto);
    font-weight: 600;
  }

  .error p {
    margin: 0.3rem 0 0;
    color: var(--texto-suave);
    font-size: 13px;
  }

  .archivo {
    display: flex;
    gap: 0.7rem;
    align-items: flex-start;
    color: var(--azul);
  }

  .archivo-nombre {
    font-weight: 600;
    color: var(--texto);
    overflow-wrap: anywhere;
  }

  .archivo-datos {
    font-size: 13px;
    color: var(--texto-suave);
  }

  .tarjetas {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 0.6rem;
    margin: 1.1rem 0;
  }

  .tarjeta {
    display: flex;
    flex-direction: column;
    padding: 0.75rem 0.9rem;
    border: 1px solid var(--borde);
    border-radius: var(--radio-chico);
    background: var(--fondo);
  }

  @media (max-width: 560px) {
    .tarjetas {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  .tarjeta.principal {
    grid-column: 1 / -1;
    background: var(--azul-suave);
    border-color: var(--azul-borde);
  }

  .numero {
    display: flex;
    align-items: center;
    gap: 0.2rem;
    font-size: 1.45rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }

  .tarjeta.principal .numero {
    color: var(--azul-texto);
  }

  .tarjeta.sube .numero {
    color: var(--naranja-texto);
  }

  .tarjeta.baja .numero {
    color: var(--azul-texto);
  }

  .rotulo {
    font-size: 13px;
    color: var(--texto-suave);
  }

  .nota {
    margin-top: 0.2rem;
    font-size: 13px;
    color: var(--texto-suave);
  }

  .advertencias {
    display: flex;
    gap: 0.6rem;
    padding: 0.8rem 1rem;
    margin-bottom: 1rem;
    border-radius: var(--radio-chico);
    background: var(--naranja-suave);
    border: 1px solid var(--naranja-borde);
    color: var(--naranja-texto);
  }

  .advertencias ul {
    margin: 0;
    padding: 0;
    list-style: none;
    color: var(--texto);
  }

  .detalles details {
    border: 1px solid var(--borde);
    border-radius: var(--radio-chico);
    margin-bottom: 0.5rem;
  }

  .detalles summary {
    padding: 0.55rem 0.9rem;
    font-weight: 600;
    cursor: pointer;
  }

  .detalles ul {
    margin: 0;
    padding: 0 0.9rem 0.6rem;
    list-style: none;
    max-height: 220px;
    overflow-y: auto;
  }

  .detalles li {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.3rem 0;
    border-top: 1px solid var(--borde);
    font-size: 13.5px;
  }

  .cambio-valor {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    font-weight: 600;
  }

  .cambio-valor.sube {
    color: var(--naranja-texto);
  }

  .cambio-valor.baja {
    color: var(--azul-texto);
  }

  .mas {
    color: var(--texto-tenue);
  }

  .reemplaza {
    display: flex;
    gap: 0.5rem;
    align-items: flex-start;
    margin: 1rem 0 0;
    font-size: 13.5px;
    color: var(--texto-suave);
  }

  .reemplaza :global(svg) {
    flex: none;
    margin-top: 2px;
    color: var(--azul);
  }
</style>
