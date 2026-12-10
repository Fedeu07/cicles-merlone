import '@fontsource-variable/inter';
import '@fontsource-variable/jost';
import './app.css';
import { mount } from 'svelte';
import App from './App.svelte';

mount(App, { target: document.getElementById('app')! });
