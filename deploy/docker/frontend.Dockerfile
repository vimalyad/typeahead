# syntax=docker/dockerfile:1
FROM node:24-alpine@sha256:ebfe2f90462722a7a4de65e91990e97fe0d401c70e0e762c5b53302f905ec1c1 AS build
WORKDIR /workspace
COPY frontend/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-fund
COPY frontend/ ./
RUN npm run build

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
LABEL org.opencontainers.image.source="https://github.com/vimalyad/typeahead"
RUN apk upgrade --no-cache && apk add --no-cache 'nginx>=1.30.7-r0'
COPY --chmod=644 deploy/docker/nginx-main.conf /etc/nginx/nginx.conf
COPY --chmod=644 deploy/docker/nginx.conf /etc/nginx/site.conf
COPY --from=build /workspace/dist /usr/share/nginx/html
RUN chmod -R a+rX /usr/share/nginx/html
USER 101:101
EXPOSE 8080
ENTRYPOINT ["nginx", "-e", "stderr", "-g", "daemon off;"]
