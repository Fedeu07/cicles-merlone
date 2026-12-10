<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ErrorApi } from '../lib/api';
  import { avisar } from '../lib/avisos.svelte';
  import { fecha, fechaHora, pesos, plural, precioVenta } from '../lib/formato';
  import { PROVEEDORES, type Config, type Lista, type Proveedor, type Sistema } from '../lib/tipos';
  import Icono from './Icono.svelte';
  import Modal from './Modal.svelte';

  let {
    listas,
    onCerrar,
    onGuardada,
    onRestaurada,
    onProgramaCerrado,
  }: {
    listas: Record<Proveedor, Lista | null>;
    onCerrar: () => void;
    onGuardada: () => void;
    onRestaurada: (p: Proveedor) => void;
    onProgramaCerrado: () => void;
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

  <section>
    <h3>Sistema</h3>
    {#if sistema}
      <dl>
        <dt>Versión</dt>
        <dd>{sistema.version}</dd>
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
</style>
