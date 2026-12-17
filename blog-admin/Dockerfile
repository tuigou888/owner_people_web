FROM node:22-alpine AS build
WORKDIR /src
# 管理端 API 地址在打包时固化，构建时通过 --build-arg 传入
ARG VITE_API_BASE=http://localhost:8080
# 部署在子路径时传入前缀（如 /admin/），与读者端共用域名时必填
ARG VITE_BASE=/
# 读者端地址（「查看站点」跳转目标）：独立域名部署时传入，子路径部署留空
ARG VITE_SITE_URL=
ENV VITE_API_BASE=$VITE_API_BASE VITE_BASE=$VITE_BASE VITE_SITE_URL=$VITE_SITE_URL
COPY package.json package-lock.json* ./
RUN npm ci || npm install
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
