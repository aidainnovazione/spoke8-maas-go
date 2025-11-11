FROM alpine:3.16

# dumb-init needed for injected secure bootstrapping entrypoint script when run in secure mode.
RUN apk add --update --no-cache zeromq dumb-init

WORKDIR /app
COPY notification-manager /app/
COPY docker/notification-manager/res /app/res
COPY docker/notification-manager/assets /app/assets


EXPOSE 9090

ENTRYPOINT ["/app/notification-manager"]

