FROM node:22-alpine AS build
WORKDIR /src
# 管理端 API 地址在打包时固化，构建时通过 --build-arg 传入
ARG VITE_API_BASE=http://localhost:8080
# 部署在子路径时传入前缀（如 /admin/），与读者端共用域名时必填
ARG VITE_BASE=/
ENV VITE_API_BASE=$VITE_API_BASE VITE_BASE=$VITE_BASE
COPY package.json package-lock.json* ./
RUN npm ci || npm install
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
