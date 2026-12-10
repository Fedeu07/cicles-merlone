<script lang="ts">
  import { onMount } from 'svelte';
  import { bloquesDeNotas } from '../lib/actualizacion';
  import { api, ErrorApi } from '../lib/api';
  import { avisar } from '../lib/avisos.svelte';
  import { fecha, fechaHora, pesos, plural, precioVenta } from '../lib/formato';
  import {
    PROVEEDORES,
    type Config,
    type EstadoActualizacion,
    type Lista,
    type Proveedor,
    type Sistema,
  } from '../lib/tipos';
  import Icono from './Icono.svelte';
  import Modal from './Modal.svelte';

  let {
    listas,
    onCerrar,
    onGuardada,
    onRestaurada,
    onProgramaCerrado,
    onActualizar,
  }: {
    listas: Record<Proveedor, Lista | null>;
    onCerrar: () => void;
    onGuardada: () => void;
    onRestaurada: (p: Proveedor) => void;
    onProgramaCerrado: () => void;
    onActualizar: (version: string) => void;
  } = $props();

  const REDONDEOS = [
    { valor: 1, texto: 'Sin redondeo (al peso)' },
    { valor: 10, texto: 'A la decena ($ 10)' },
    { valor: 50, texto: 'A $ 50' },
    { valor: 100, texto: 'A la centena ($ 100)' },
    { valor: 500, texto: 'A $ 500' },
    { valor: 1000, texto: 'Al millar ($ 1.000)' },
  ];
  const COSTO_EJEMPLO = 1790;

  let guardada = $state<Config | null>(null);
  let recargos: (number | null)[] = $state([]);
  let redondeo = $state(100);
  let mostrarCosto = $state(false);
  let sistema = $state<Sistema | null>(null);
  let error = $state('');
  let guardando = $state(false);
  let confirmando = $state<Proveedor | 'cerrar' | null>(null);
  let buscandoActualizacion = $state(false);
  let actualizacion = $state<EstadoActualizacion | null>(null);
  let errorActualizacion = $state('');

  onMount(async () => {
    try {
      const [c, s] = await Promise.all([api.config(), api.sistema()]);
      cargar(c);
      sistema = s;
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : String(e);
    }
  });

  function cargar(c: Config) {
    guardada = c;
    recargos = [...c.recargos];
    redondeo = c.redondeo;
    mostrarCosto = c.mostrar_costo;
  }

  const recargosValidos = $derived(
    recargos.every((r) => r !== null && Number.isFinite(r) && r >= 0 && r <= 1000),
  );
  const cambio = $derived(
    guardada !== null &&
      (redondeo !== guardada.redondeo ||
        mostrarCosto !== guardada.mostrar_costo ||
        recargos.some((r, i) => r !== guardada!.recargos[i])),
  );

  async function guardar(e: SubmitEvent) {
    e.preventDefault();
    if (!recargosValidos) return;
    guardando = true;
    error = '';
    try {
      cargar(
        await api.guardarConfig({ recargos: recargos as number[], redondeo, mostrar_costo: mostrarCosto }),
      );
      avisar('Configuración guardada');
      onGuardada();
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : String(e);
    } finally {
      guardando = false;
    }
  }

  async function restaurar(p: Proveedor) {
    confirmando = null;
    try {
      await api.restaurarAnterior(p);
      onRestaurada(p);
    } catch (e) {
      avisar(e instanceof ErrorApi ? e.message : String(e), 'error');
    }
  }

  async function buscarActualizacion() {
    buscandoActualizacion = true;
    errorActualizacion = '';
    try {
      actualizacion = await api.buscarActualizacion();
    } catch (e) {
      actualizacion = null;
      errorActualizacion = e instanceof ErrorApi ? e.message : String(e);
    } finally {
      buscandoActualizacion = false;
    }
  }

  async function cerrarPrograma() {
    try {
      await api.cerrarPrograma();
      onProgramaCerrado();
    } catch (e) {
      avisar(e instanceof ErrorApi ? e.message : String(e), 'error');
    }
  }
</script>

<Modal titulo="Configuración" variante="lateral" {onCerrar}>
  {#if error}
    <p class="error" role="alert">{error}</p>
  {/if}

  {#if guardada}
    <form onsubmit={guardar}>
      <section>
        <h3>Precios de venta</h3>
        <div class="recargos">
          {#each recargos as _, i (i)}
            <label class="campo">
              <span>Recargo {i + 1}</span>
              <span class="con-sufijo">
                <input
                  type="number"
                  min="0"
                  max="1000"
                  step="0.5"
                  required
                  bind:value={recargos[i]}
                  data-testid="recargo-{i + 1}"
                />
                <span class="sufijo">%</span>
              </span>
            </label>
          {/each}
        </div>

        <label class="campo">
          <span>Redondeo <small>(siempre hacia arriba)</small></span>
          <select bind:value={redondeo} data-testid="redondeo">
            {#each REDONDEOS as r (r.valor)}
              <option value={r.valor}>{r.texto}</option>
            {/each}
          </select>
        </label>

        {#if recargosValidos}
          <p class="ejemplo">
            Ejemplo: un costo de <strong>{pesos(COSTO_EJEMPLO)}</strong> queda en
            {#each recargos as r, i (i)}
              <strong class="p{i % 2}">{pesos(precioVenta(COSTO_EJEMPLO, r!, redondeo))}</strong>{i <
              recargos.length - 2
                ? ', '
                : i === recargos.length - 2
                  ? ' y '
                  : '.'}
            {/each}
          </p>
        {:else}
          <p class="error">Los recargos tienen que ser números entre 0 y 1000.</p>
        {/if}
      </section>

      <section>
        <h3>Pantalla</h3>
        <label class="tilde">
          <input type="checkbox" bind:checked={mostrarCosto} data-testid="mostrar-costo" />
          <span>
            <strong>Mostrar el costo</strong>
            <small>Muestra el precio del proveedor al lado de los precios de venta.</small>
          </span>
        </label>
      </section>

      <div class="guardar">
        <button class="boton primario" type="submit" disabled={!cambio || !recargosValidos || guardando}>
          {guardando ? 'Guardando…' : 'Guardar cambios'}
        </button>
      </div>
    </form>
  {/if}

  <section>
    <h3>Listas cargadas</h3>
    {#each PROVEEDORES as { id, nombre } (id)}
      {@const l = listas[id]}
      <div class="lista">
        <div class="lista-titulo">{nombre}</div>
        {#if l?.importacion}
          <div class="lista-dato">
            {l.importacion.fecha_lista ? `Lista del ${fecha(l.importacion.fecha_lista)}` : 'Lista sin fecha'} ·
            {plural(l.importacion.resumen.productos, 'producto', 'productos')}
          </div>
          <div class="lista-dato tenue">
            Cargada el {fechaHora(l.importacion.importada_en)} · {l.importacion.archivo}
          </div>
          {#if l.anterior}
            {#if confirmando === id}
              <div class="confirmar">
                <span>¿Descartar la lista actual y volver a la anterior?</span>
                <button class="boton" type="button" onclick={() => (confirmando = null)}>No</button>
                <button class="boton acento" type="button" onclick={() => restaurar(id)}>Sí, volver</button>
              </div>
            {:else}
              <button class="boton fantasma enlace" type="button" onclick={() => (confirmando = id)}>
                <Icono nombre="deshacer" tamano={16} />
                Volver a la lista anterior
                {l.anterior.fecha_lista ? `(del ${fecha(l.anterior.fecha_lista)})` : ''}
              </button>
            {/if}
          {/if}
        {:else}
          <div class="lista-dato tenue">Todavía no se cargó ninguna lista.</div>
        {/if}
      </div>
    {/each}
  </section>

  <section data-testid="seccion-actualizaciones">
    <h3>Actualizaciones</h3>
    {#if sistema}
      <p class="version">
        Versión instalada: <strong data-testid="version-actual">{sistema.version}</strong>
      </p>
    {/if}

    {#if actualizacion?.hay_nueva}
      <div class="nueva" data-testid="actualizacion-nueva">
        <div class="nueva-titulo">
          <Icono nombre="descargar" tamano={18} />
          Hay una versión nueva: <strong>{actualizacion.ultima}</strong>
        </div>
        {#if actualizacion.publicada_en}
          <div class="tenue">Publicada el {fecha(actualizacion.publicada_en.slice(0, 10))}</div>
        {/if}
        {#if actualizacion.notas}
          <div class="notas" data-testid="notas-actualizacion">
            {#each bloquesDeNotas(actualizacion.notas) as b, i (i)}
              {#if b.tipo === 'titulo'}
                <h4>{b.texto}</h4>
              {:else if b.tipo === 'item'}
                <p class="item">{b.texto}</p>
              {:else}
                <p>{b.texto}</p>
              {/if}
            {/each}
          </div>
        {/if}
        {#if actualizacion.puede_actualizar}
          <button
            class="boton primario"
            type="button"
            onclick={() => onActualizar(actualizacion!.ultima!)}
            data-testid="actualizar-ahora"
          >
            <Icono nombre="actualizar" tamano={16} />
            Actualizar ahora
          </button>
          <p class="tenue chico">
            Tarda uno o dos minutos. Antes se hace una copia de seguridad de los datos.
          </p>
        {:else if actualizacion.motivo}
          <p class="tenue">{actualizacion.motivo}</p>
        {/if}
      </div>
    {:else if actualizacion}
      <p class="al-dia" data-testid="resultado-actualizacion">
        {#if actualizacion.motivo}
          {actualizacion.motivo}
        {:else}
          <Icono nombre="ok" tamano={16} /> Tenés la última versión.
        {/if}
      </p>
    {/if}
    {#if errorActualizacion}
      <p class="error" role="alert" data-testid="error-actualizacion">{errorActualizacion}</p>
    {/if}

    {#if !actualizacion?.hay_nueva}
      <button
        class="boton"
        type="button"
        onclick={buscarActualizacion}
        disabled={buscandoActualizacion}
        data-testid="buscar-actualizaciones"
      >
        <Icono nombre="actualizar" tamano={16} />
        {buscandoActualizacion ? 'Buscando…' : 'Buscar actualizaciones'}
      </button>
    {/if}
  </section>

  <section>
    <h3>Sistema</h3>
    {#if sistema}
      <dl>
        <dt>Datos</dt>
        <dd class="ruta">{sistema.carpeta_datos}</dd>
      </dl>
    {/if}
    {#if confirmando === 'cerrar'}
      <div class="confirmar">
        <span>¿Cerrar el programa? Para volver a usarlo, abrilo desde su ícono.</span>
        <button class="boton" type="button" onclick={() => (confirmando = null)}>No</button>
        <button class="boton acento" type="button" onclick={cerrarPrograma}>Sí, cerrar</button>
      </div>
    {:else}
      <button class="boton peligro" type="button" onclick={() => (confirmando = 'cerrar')}>
        <Icono nombre="apagar" tamano={16} />
        Cerrar el programa
      </button>
    {/if}
  </section>
</Modal>

<style>
  section {
    padding-bottom: 1.4rem;
    margin-bottom: 1.4rem;
    border-bottom: 1px solid var(--borde);
  }

  section:last-child {
    border-bottom: none;
    margin-bottom: 0;
  }

  h3 {
    margin: 0 0 0.9rem;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--texto-suave);
  }

  .recargos {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.8rem;
  }

  .campo {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    margin-bottom: 0.8rem;
    font-weight: 550;
  }

  .campo small {
    font-weight: 400;
    color: var(--texto-suave);
  }

  .con-sufijo {
    position: relative;
  }

  input[type='number'],
  select {
    width: 100%;
    height: 42px;
    padding: 0 0.8rem;
    border: 1px solid var(--borde-fuerte);
    border-radius: var(--radio-chico);
    background: var(--superficie);
    font-variant-numeric: tabular-nums;
  }

  input[type='number'] {
    padding-right: 2rem;
  }

  input:focus,
  select:focus {
    border-color: var(--azul);
    outline: 3px solid color-mix(in srgb, var(--azul) 25%, transparent);
  }

  .sufijo {
    position: absolute;
    right: 0.8rem;
    top: 50%;
    transform: translateY(-50%);
    color: var(--texto-suave);
    pointer-events: none;
  }

  .ejemplo {
    margin: 0.2rem 0 0;
    padding: 0.7rem 0.9rem;
    border-radius: var(--radio-chico);
    background: var(--fondo);
    font-size: 13.5px;
    color: var(--texto-suave);
  }

  .ejemplo strong {
    color: var(--texto);
    font-variant-numeric: tabular-nums;
  }

  .ejemplo .p0 {
    color: #0b4f72;
  }

  .ejemplo .p1 {
    color: #8a3c12;
  }

  .tilde {
    display: flex;
    gap: 0.75rem;
    align-items: flex-start;
    cursor: pointer;
  }

  .tilde input {
    width: 20px;
    height: 20px;
    margin-top: 2px;
    accent-color: var(--azul);
  }

  .tilde span {
    display: flex;
    flex-direction: column;
  }

  .tilde small {
    color: var(--texto-suave);
  }

  .guardar {
    display: flex;
    justify-content: flex-end;
    margin: -0.4rem 0 1.4rem;
  }

  .lista {
    padding: 0.7rem 0;
  }

  .lista + .lista {
    border-top: 1px dashed var(--borde);
  }

  .lista-titulo {
    font-weight: 650;
    color: var(--azul-texto);
  }

  .lista-dato {
    font-size: 13.5px;
  }

  .tenue {
    color: var(--texto-suave);
    overflow-wrap: anywhere;
  }

  .enlace {
    height: 34px;
    margin-top: 0.35rem;
    padding: 0 0.6rem;
    margin-left: -0.6rem;
    color: var(--azul-texto);
    font-size: 13.5px;
  }

  .confirmar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.5rem;
    padding: 0.7rem;
    border-radius: var(--radio-chico);
    background: var(--naranja-suave);
    border: 1px solid var(--naranja-borde);
    font-size: 13.5px;
  }

  .confirmar span {
    flex: 1 1 100%;
  }

  .confirmar .boton {
    height: 34px;
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 0.3rem 1rem;
    margin: 0 0 1rem;
    font-size: 13.5px;
  }

  dt {
    color: var(--texto-suave);
  }

  dd {
    margin: 0;
  }

  .ruta {
    font-family: ui-monospace, monospace;
    font-size: 12.5px;
    overflow-wrap: anywhere;
  }

  .error {
    color: var(--peligro);
    font-size: 13.5px;
  }

  .version {
    margin: 0 0 0.8rem;
    font-size: 13.5px;
  }

  .al-dia {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin: 0 0 0.8rem;
    font-size: 13.5px;
    color: var(--azul-texto);
  }

  .nueva {
    padding: 0.9rem;
    border-radius: var(--radio-chico);
    background: var(--azul-suave);
    border: 1px solid var(--azul-borde);
    font-size: 13.5px;
  }

  .nueva-titulo {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 14.5px;
    color: var(--azul-texto);
  }

  .notas {
    margin: 0.7rem 0 0.9rem;
    padding: 0.6rem 0.8rem;
    max-height: 220px;
    overflow-y: auto;
    border-radius: var(--radio-chico);
    background: var(--superficie);
  }

  .notas h4 {
    margin: 0.5rem 0 0.2rem;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--naranja-texto);
  }

  .notas h4:first-child {
    margin-top: 0;
  }

  .notas p {
    margin: 0.2rem 0;
  }

  .notas .item {
    position: relative;
    padding-left: 0.9rem;
  }

  .notas .item::before {
    content: '';
    position: absolute;
    left: 0.1rem;
    top: 0.55em;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--naranja);
  }

  .chico {
    margin: 0.5rem 0 0;
    font-size: 12.5px;
  }
</style>
