# Entorno de desarrollo aislado de Cicles Merlone.
#
# Contiene todo lo necesario para trabajar en el proyecto (Go, Node y el
# Chromium de Playwright para las pruebas de punta a punta) sin instalar nada
# en la computadora. Se usa a través del Makefile (`make entorno`).
#
# Si cambiás la versión de Playwright acá, cambiala también en web/package.json
# (@playwright/test): ambas tienen que coincidir.

FROM node:24-bookworm AS node

FROM golang:1.27-bookworm

# Node + npm copiados desde la imagen oficial de Node.
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

# Chromium para las pruebas de punta a punta (Playwright).
ARG PLAYWRIGHT_VERSION=1.65.2
ENV PLAYWRIGHT_BROWSERS_PATH=/opt/playwright
RUN npx -y playwright@${PLAYWRIGHT_VERSION} install --with-deps chromium \
 && chmod -R a+rX /opt/playwright \
 && rm -rf /root/.npm

# Cachés escribibles por cualquier usuario: el contenedor corre con el mismo
# usuario que la computadora para que los archivos generados no queden como root.
RUN mkdir -p /cache/go-build /cache/go-mod /cache/npm /cache/home \
 && chmod -R 1777 /cache

ENV GOCACHE=/cache/go-build \
    GOMODCACHE=/cache/go-mod \
    GOTOOLCHAIN=local \
    GOFLAGS=-buildvcs=false \
    npm_config_cache=/cache/npm \
    npm_config_update_notifier=false \
    HOME=/cache/home

WORKDIR /work
