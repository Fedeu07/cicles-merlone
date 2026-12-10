<script lang="ts">
  // Pantalla que tapa todo mientras el programa se actualiza: descarga la
  // versión nueva, espera a que el programa se reinicie y recarga la página.
  import { onMount } from 'svelte';
  import { CLAVE_ACTUALIZADO, esperarReinicio } from '../lib/actualizacion';
  import { api, ErrorApi } from '../lib/api';

  let {
    version,
    onFallo,
  }: {
    version: string; // la versión nueva
    onFallo: (mensaje: string) => void; // no se pudo: vuelve a la pantalla normal
  } = $props();

  let fase = $state<'descargando' | 'reiniciando' | 'sin_respuesta'>('descargando');

  onMount(async () => {
    let instancia: string;
    try {
      instancia = (await api.salud()).instancia;
      await api.aplicarActualizacion();
    } catch (e) {
      onFallo(e instanceof ErrorApi ? e.message : String(e));
      return;
    }
    fase = 'reiniciando';
    const r = await esperarReinicio({
      instanciaAnterior: instancia,
      versionNueva: version,
      consultar: api.salud,
    });
    if (r.resultado === 'actualizado') {
      sessionStorage.setItem(CLAVE_ACTUALIZADO, r.version);
      location.reload();
    } else if (r.resultado === 'revertido') {
      onFallo(
        `La versión ${version} no pudo arrancar, así que el programa volvió solo a la ${r.version}. Todo sigue funcionando como antes.`,
      );
    } else {
      fase = 'sin_respuesta';
    }
  });
</script>

<div class="fondo">
  <div class="tarjeta" role="status" aria-live="polite" data-testid="actualizando">
    <img src="/logo.png" alt="" width="84" height="84" />
    {#if fase === 'sin_respuesta'}
      <h2>El programa no responde</h2>
      <p>
        Cerrá esta pestaña y abrí Cicles Merlone desde el ícono del escritorio. Si no abre, reiniciá la
        computadora.
      </p>
    {:else}
      <div class="girando" aria-hidden="true"></div>
      <h2>Actualizando a la versión {version}</h2>
      <p>
        {fase === 'descargando' ? 'Descargando la versión nueva…' : 'Reiniciando el programa…'}
        <br />No cierres esta pestaña: se va a recargar sola.
      </p>
    {/if}
  </div>
</div>

<style>
  .fondo {
    position: fixed;
    inset: 0;
    z-index: 100;
    display: grid;
    place-items: center;
    padding: 1.5rem;
    background: color-mix(in srgb, var(--fondo) 88%, transparent);
    backdrop-filter: blur(3px);
  }

  .tarjeta {
    width: min(440px, 100%);
    padding: 2rem 2rem 1.6rem;
    border-radius: var(--radio);
    background: var(--superficie);
    box-shadow: var(--sombra-alta);
    text-align: center;
  }

  h2 {
    margin: 0.9rem 0 0.4rem;
    font-family: var(--fuente-marca);
    font-size: 21px;
    color: var(--azul-texto);
  }

  p {
    margin: 0;
    color: var(--texto-suave);
    line-height: 1.55;
  }

  .girando {
    width: 30px;
    height: 30px;
    margin: 1rem auto 0;
    border: 3px solid var(--azul-borde);
    border-top-color: var(--naranja);
    border-radius: 50%;
    animation: girar 0.9s linear infinite;
  }

  @keyframes girar {
    to {
      transform: rotate(360deg);
    }
  }
</style>
