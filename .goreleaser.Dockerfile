FROM scratch

COPY prometheus-nginxlog-exporter /prometheus-nginxlog-exporter

EXPOSE 8100
ENTRYPOINT ["/prometheus-nginxlog-exporter"]
