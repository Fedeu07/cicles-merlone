<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icono from './Icono.svelte';

  let {
    titulo,
    variante = 'centrado',
    onCerrar,
    children,
    pie,
  }: {
    titulo: string;
    variante?: 'centrado' | 'lateral';
    onCerrar: () => void;
    children: Snippet;
    pie?: Snippet;
  } = $props();

  let dialogo: HTMLDialogElement;

  $effect(() => {
    dialogo.showModal();
    return () => dialogo.open && dialogo.close();
  });

  function alHacerClic(e: MouseEvent) {
    // Clic en el fondo oscuro (fuera del contenido): cierra.
    if (e.target === dialogo) onCerrar();
  }
</script>

<dialog
  bind:this={dialogo}
  class={variante}
  aria-label={titulo}
  onclick={alHacerClic}
  oncancel={(e) => {
    e.preventDefault();
    onCerrar();
  }}
>
  <div class="caja">
    <header>
      <h2>{titulo}</h2>
      <button class="boton icono fantasma" aria-label="Cerrar" onclick={onCerrar}>
        <Icono nombre="cerrar" />
      </button>
    </header>
    <div class="cuerpo">
      {@render children()}
    </div>
    {#if pie}
      <footer>{@render pie()}</footer>
    {/if}
  </div>
</dialog>

<style>
  dialog {
    padding: 0;
    border: none;
    background: transparent;
    max-width: none;
    max-height: none;
    color: inherit;
  }

  dialog::backdrop {
    background: rgb(15 40 60 / 0.38);
    backdrop-filter: blur(2px);
  }

  .caja {
    display: flex;
    flex-direction: column;
    background: var(--superficie);
    box-shadow: var(--sombra-alta);
    overflow: hidden;
  }

  .centrado .caja {
    width: min(680px, calc(100vw - 2rem));
    max-height: calc(100vh - 3rem);
    border-radius: 16px;
    animation: aparecer 0.18s ease-out;
  }

  .lateral {
    margin: 0 0 0 auto;
    height: 100vh;
  }

  .lateral .caja {
    width: min(460px, 100vw);
    height: 100vh;
    animation: deslizar 0.2s ease-out;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 1rem 1rem 0.75rem 1.5rem;
    border-bottom: 1px solid var(--borde);
  }

  h2 {
    margin: 0;
    font-family: var(--fuente-marca);
    font-size: 1.3rem;
    font-weight: 500;
    color: var(--azul-texto);
  }

  .cuerpo {
    padding: 1.25rem 1.5rem;
    overflow-y: auto;
    flex: 1;
  }

  footer {
    display: flex;
    justify-content: flex-end;
    gap: 0.6rem;
    padding: 0.9rem 1.5rem;
    border-top: 1px solid var(--borde);
    background: var(--fondo);
  }

  @keyframes aparecer {
    from {
      opacity: 0;
      transform: translateY(8px) scale(0.98);
    }
  }

  @keyframes deslizar {
    from {
      transform: translateX(24px);
      opacity: 0.6;
    }
  }
</style>
