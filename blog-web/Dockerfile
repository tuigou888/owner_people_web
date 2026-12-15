FROM node:22-alpine AS build
WORKDIR /src
ENV NUXT_TELEMETRY_DISABLED=1
COPY package.json package-lock.json* ./
RUN npm ci || npm install
COPY . .
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production NUXT_TELEMETRY_DISABLED=1 PORT=3000
COPY --from=build /src/.output ./
EXPOSE 3000
CMD ["node", "server/index.mjs"]
