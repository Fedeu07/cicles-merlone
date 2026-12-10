<script lang="ts">
  import { cantidad } from '../lib/formato';
  import { PROVEEDORES, type Proveedor } from '../lib/tipos';
  import Icono from './Icono.svelte';

  let {
    proveedor,
    conteos,
    onCambiar,
    onCargar,
    onConfigurar,
  }: {
    proveedor: Proveedor;
    conteos: Record<Proveedor, number | null>; // resultados por lista mientras se busca
    onCambiar: (p: Proveedor) => void;
    onCargar: () => void;
    onConfigurar: () => void;
  } = $props();

  function alTeclear(e: KeyboardEvent) {
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
    const i = PROVEEDORES.findIndex((p) => p.id === proveedor);
    const siguiente =
      PROVEEDORES[(i + (e.key === 'ArrowRight' ? 1 : -1) + PROVEEDORES.length) % PROVEEDORES.length];
    onCambiar(siguiente.id);
    (document.getElementById(`pestana-${siguiente.id}`) as HTMLElement | null)?.focus();
  }
</script>

<header class="barra">
  <div class="interior">
    <div class="marca">
      <img src="/logo.png" alt="" width="44" height="44" />
      <div>
        <div class="nombre">Cicles Merlone</div>
        <div class="bajada">Lista de precios</div>
      </div>
    </div>

    <div class="pestanas" role="tablist" aria-label="Proveedor" tabindex="-1" onkeydown={alTeclear}>
      {#each PROVEEDORES as p (p.id)}
        <button
          id="pestana-{p.id}"
          role="tab"
          aria-selected={proveedor === p.id}
          tabindex={proveedor === p.id ? 0 : -1}
          class:activa={proveedor === p.id}
          onclick={() => onCambiar(p.id)}
        >
          {p.nombre}
          {#if conteos[p.id] !== null}
            <span class="conteo" class:cero={conteos[p.id] === 0}>{cantidad(conteos[p.id]!)}</span>
          {/if}
        </button>
      {/each}
    </div>

    <div class="acciones">
      <button class="boton primario" onclick={onCargar}>
        <Icono nombre="subir" tamano={18} />
        <span class="texto-boton">Cargar lista</span>
      </button>
      <button
        class="boton icono fantasma"
        aria-label="Configuración"
        title="Configuración"
        onclick={onConfigurar}
      >
        <Icono nombre="ajustes" />
      </button>
    </div>
  </div>
</header>

<style>
  .barra {
    position: sticky;
    top: 0;
    z-index: 10;
    background: rgb(255 255 255 / 0.92);
    backdrop-filter: saturate(1.4) blur(8px);
    border-bottom: 1px solid var(--borde);
  }

  .interior {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: 1rem;
    max-width: 1180px;
    margin: 0 auto;
    padding: 0.6rem 1.25rem;
  }

  .marca {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    min-width: 0;
  }

  .marca img {
    flex: none;
    border-radius: 50%;
  }

  .nombre {
    font-family: var(--fuente-marca);
    font-size: 1.3rem;
    font-weight: 500;
    line-height: 1.1;
    color: var(--azul-texto);
    letter-spacing: 0.01em;
    white-space: nowrap;
  }

  .bajada {
    font-size: 0.8rem;
    font-weight: 500;
    color: var(--naranja-texto);
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .pestanas {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 12px;
    background: var(--azul-suave);
    border: 1px solid var(--azul-borde);
  }

  .pestanas button {
    display: flex;
    align-items: center;
    gap: 0.45rem;
    height: 38px;
    padding: 0 1.25rem;
    border: none;
    border-radius: 9px;
    background: transparent;
    font-weight: 600;
    color: var(--azul-texto);
    transition:
      background 0.15s,
      color 0.15s,
      box-shadow 0.15s;
  }

  .pestanas button:hover:not(.activa) {
    background: rgb(255 255 255 / 0.6);
  }

  .pestanas button.activa {
    background: var(--azul);
    color: #fff;
    box-shadow: 0 1px 3px rgb(5 157 215 / 0.35);
  }

  .conteo {
    min-width: 1.5rem;
    padding: 0 0.4rem;
    border-radius: 999px;
    font-size: 12px;
    line-height: 20px;
    text-align: center;
    background: var(--naranja);
    color: #fff;
  }

  .conteo.cero {
    background: rgb(0 0 0 / 0.12);
    color: inherit;
  }

  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: 0.4rem;
  }

  @media (max-width: 760px) {
    .interior {
      grid-template-columns: 1fr auto;
    }
    .pestanas {
      grid-column: 1 / -1;
      grid-row: 2;
      justify-self: stretch;
    }
    .pestanas button {
      flex: 1;
      justify-content: center;
    }
    .bajada,
    .texto-boton {
      display: none;
    }
  }
</style>
