FROM node:22-alpine AS build
WORKDIR /src/blog-web
ENV NUXT_TELEMETRY_DISABLED=1
COPY blog-web/package.json blog-web/package-lock.json* ./
RUN npm ci || npm install
COPY blog-web/ ./
COPY docs/ /src/docs/
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production NUXT_TELEMETRY_DISABLED=1 PORT=3000
COPY --from=build /src/blog-web/.output ./
EXPOSE 3000
CMD ["node", "server/index.mjs"]
