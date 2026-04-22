FROM openresty/openresty:alpine-fat

RUN luarocks install lua-resty-jwt

EXPOSE 80 443

CMD ["/usr/local/openresty/bin/openresty", "-g", "daemon off;"]