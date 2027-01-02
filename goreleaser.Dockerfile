FROM alpine AS config
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/pwgen .
RUN ./pwgen &>/dev/null

FROM gcr.io/distroless/static:nonroot
ARG TARGETPLATFORM
COPY --from=config /root/.config/pwgen-go .config/pwgen-go
WORKDIR /
COPY $TARGETPLATFORM/pwgen /
ENTRYPOINT ["/pwgen"]
