<script lang="ts">
  import { avisos } from '../lib/avisos.svelte';
  import Icono from './Icono.svelte';
</script>

<div class="avisos" role="status" aria-live="polite">
  {#each avisos as a (a.id)}
    <div class="aviso {a.tipo}">
      <Icono nombre={a.tipo === 'ok' ? 'ok' : 'alerta'} tamano={18} />
      <span>{a.texto}</span>
    </div>
  {/each}
</div>

<style>
  .avisos {
    position: fixed;
    left: 50%;
    bottom: 1.5rem;
    transform: translateX(-50%);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    z-index: 50;
    pointer-events: none;
  }

  .aviso {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1rem;
    border-radius: 999px;
    background: #12324a;
    color: #fff;
    font-weight: 500;
    box-shadow: var(--sombra-alta);
    animation: subir 0.2s ease-out;
  }

  .aviso.ok :global(svg) {
    color: #6fd0f5;
  }

  .aviso.error {
    background: var(--peligro);
  }

  @keyframes subir {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
  }
</style>
