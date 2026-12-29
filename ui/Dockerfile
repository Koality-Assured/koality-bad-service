# Local training build for the bundled UI. Static assets plus a Node proxy
# server; the composed runtime attaches only to the internal network.
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY tsconfig.json ./
COPY src ./src
COPY public ./public
RUN npm run check && npm run build

FROM node:22-alpine
WORKDIR /app
COPY --from=build /app/dist ./dist
COPY --from=build /app/public ./public
COPY server.mjs ./
EXPOSE 3000
ENTRYPOINT ["node", "server.mjs"]
