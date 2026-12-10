<script lang="ts">
  import { tick } from 'svelte';
  import { resaltar } from '../lib/busqueda';
  import { pesos, porcentaje } from '../lib/formato';
  import type { Producto } from '../lib/tipos';

  let {
    productos,
    consulta,
    seleccion = -1,
    recargos,
    mostrarCosto,
    onCopiar,
  }: {
    productos: Producto[];
    consulta: string;
    seleccion?: number;
    recargos: number[];
    mostrarCosto: boolean;
    onCopiar: (texto: string, valor: number) => void;
  } = $props();

  // Se dibujan de a tandas a medida que se baja, para que sea fluido aunque
  // la lista tenga miles de productos.
  const TANDA = 80;
  let limite = $state(TANDA);
  let centinela: HTMLDivElement | undefined = $state();

  $effect.pre(() => {
    void productos; // al cambiar los resultados se vuelve a la primera tanda
    limite = TANDA;
  });

  $effect(() => {
    if (!centinela) return;
    const obs = new IntersectionObserver(
      (entradas) => {
        if (entradas[0].isIntersecting) limite += TANDA;
      },
      { rootMargin: '800px' },
    );
    obs.observe(centinela);
    return () => obs.disconnect();
  });

  // El resultado elegido con Enter se lleva al centro de la pantalla. Si todavía
  // no se dibujó (está más abajo de la tanda actual), primero se dibuja.
  let tabla: HTMLDivElement | undefined = $state();
  $effect(() => {
    if (seleccion < 0) return;
    if (seleccion >= limite) {
      limite = (Math.floor(seleccion / TANDA) + 1) * TANDA;
      return;
    }
    const indice = seleccion;
    tick().then(() => {
      tabla?.querySelector(`[data-indice="${indice}"]`)?.scrollIntoView({ block: 'center' });
    });
  });

  const visibles = $derived(productos.slice(0, limite));
  const columnas = $derived(recargos.length + (mostrarCosto ? 1 : 0));

  function detalle(p: Producto): string {
    return [p.categoria || p.rubro, p.codigo ? `Cód. ${p.codigo}` : ''].filter(Boolean).join(' · ');
  }
</script>

<div bind:this={tabla} class="tabla" role="table" aria-label="Productos" style="--columnas: {columnas}">
  <div class="fila cabecera" role="row">
    <div class="col-nombre" role="columnheader">Producto</div>
    {#if mostrarCosto}
      <div class="col-precio costo" role="columnheader">Costo</div>
    {/if}
    {#each recargos as r, i (i)}
      <div class="col-precio p{i % 2}" role="columnheader">
        <span class="chip">+{porcentaje(r)}</span>
      </div>
    {/each}
  </div>

  {#each visibles as p, n (n)}
    <div
      class="fila"
      role="row"
      data-indice={n}
      class:apagada={p.estado !== 'disponible'}
      class:seleccionada={n === seleccion}
      aria-current={n === seleccion ? 'true' : undefined}
    >
      <div class="col-nombre" role="cell">
        <div class="nombre">
          {#each resaltar(p.nombre, consulta) as t, k (k)}{#if t.marcado}<mark>
                {t.texto}
              </mark>{:else}{t.texto}{/if}{/each}
        </div>
        {#if detalle(p)}
          <div class="detalle">{detalle(p)}</div>
        {/if}
      </div>

      {#if p.estado === 'disponible'}
        {#if mostrarCosto}
          <div class="col-precio costo" role="cell">
            <span class="valor-costo">{p.costo !== undefined ? pesos(p.costo) : ''}</span>
          </div>
        {/if}
        {#each p.precios as valor, i (i)}
          <div class="col-precio p{i % 2}" role="cell">
            <button
              class="precio"
              title="Copiar precio"
              onclick={() => onCopiar(String(Math.round(valor)), valor)}
              aria-label="{pesos(valor)} con {porcentaje(recargos[i])} de recargo. Copiar."
            >
              {pesos(valor)}
            </button>
          </div>
        {/each}
      {:else}
        <div class="col-estado" role="cell">
          {#if p.estado === 'sin_stock'}
            <span class="etiqueta sin-stock">Sin stock</span>
          {:else}
            <span class="etiqueta sin-precio">Sin precio</span>
          {/if}
        </div>
      {/if}
    </div>
  {/each}
</div>

{#if limite < productos.length}
  <div bind:this={centinela} class="centinela" aria-hidden="true">Cargando más…</div>
{/if}

<style>
  .tabla {
    background: var(--superficie);
    border: 1px solid var(--borde);
    border-radius: var(--radio);
    box-shadow: var(--sombra);
  }

  .fila {
    display: grid;
    grid-template-columns: minmax(0, 1fr) repeat(var(--columnas), 132px);
    align-items: center;
    min-height: 58px;
    border-bottom: 1px solid var(--borde);
  }

  .fila:last-child {
    border-bottom: none;
    border-radius: 0 0 var(--radio) var(--radio);
  }

  .fila:not(.cabecera):hover {
    background: #fafcfe;
  }

  .fila.seleccionada,
  .fila.seleccionada:hover {
    background: var(--azul-suave);
    box-shadow: inset 4px 0 0 var(--naranja);
  }

  .cabecera {
    position: sticky;
    top: var(--alto-barra, 65px);
    z-index: 2;
    min-height: 44px;
    background: rgb(255 255 255 / 0.96);
    backdrop-filter: blur(6px);
    border-radius: var(--radio) var(--radio) 0 0;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--texto-suave);
  }

  .col-nombre {
    padding: 0.55rem 1.1rem;
    min-width: 0;
  }

  .nombre {
    font-size: 16px;
    font-weight: 550;
    overflow-wrap: anywhere;
  }

  .detalle {
    margin-top: 1px;
    font-size: 13.5px;
    color: var(--texto-tenue);
  }

  .col-precio {
    align-self: stretch;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    padding: 0 0.9rem;
  }

  .col-precio.p0 {
    background: rgb(5 157 215 / 0.045);
  }

  .col-precio.p1 {
    background: rgb(224 118 63 / 0.05);
  }

  .chip {
    padding: 2px 9px;
    border-radius: 999px;
    letter-spacing: 0.02em;
  }

  .cabecera .p0 .chip {
    background: var(--azul-suave);
    color: var(--azul-texto);
    border: 1px solid var(--azul-borde);
  }

  .cabecera .p1 .chip {
    background: var(--naranja-suave);
    color: var(--naranja-texto);
    border: 1px solid var(--naranja-borde);
  }

  .precio {
    padding: 0.3rem 0.5rem;
    margin-right: -0.5rem;
    border: 1px solid transparent;
    border-radius: 7px;
    background: transparent;
    font-size: 16px;
    font-weight: 650;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    transition:
      background 0.12s,
      border-color 0.12s;
  }

  .precio:hover {
    background: var(--superficie);
    border-color: var(--borde-fuerte);
  }

  .p0 .precio {
    color: #0b4f72;
  }

  .p1 .precio {
    color: #8a3c12;
  }

  .valor-costo {
    font-variant-numeric: tabular-nums;
    color: var(--texto-suave);
    white-space: nowrap;
  }

  .col-estado {
    grid-column: span var(--columnas);
    display: flex;
    justify-content: center;
    padding: 0 0.9rem;
  }

  .apagada .nombre {
    color: var(--texto-suave);
    font-weight: 500;
  }

  .centinela {
    padding: 1.5rem;
    text-align: center;
    color: var(--texto-tenue);
  }

  @media (max-width: 760px) {
    .fila {
      grid-template-columns: repeat(var(--columnas), minmax(0, 1fr));
    }
    .col-nombre {
      grid-column: 1 / -1;
      padding-bottom: 0.2rem;
    }
    .cabecera .col-nombre {
      display: none;
    }
    .col-precio {
      justify-content: flex-start;
      padding: 0.25rem 1.1rem 0.6rem;
      background: none !important;
    }
    .col-estado {
      grid-column: 1 / -1;
      justify-content: flex-start;
      padding: 0 1.1rem 0.6rem;
    }
  }
</style>
