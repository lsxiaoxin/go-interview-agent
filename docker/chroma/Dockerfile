ARG CHROMA_IMAGE=docker.m.daocloud.io/chromadb/chroma:1.5.3

FROM ${CHROMA_IMAGE}

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*
