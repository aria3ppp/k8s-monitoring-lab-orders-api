ARG NGINX_IMAGE=mirror.gcr.io/nginxinc/nginx-unprivileged:1.27-alpine

FROM ${NGINX_IMAGE}

COPY default.conf /etc/nginx/conf.d/default.conf
COPY index.html app.js styles.css /usr/share/nginx/html/
COPY fonts/ /usr/share/nginx/html/fonts/

EXPOSE 8080
