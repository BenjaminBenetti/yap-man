# Speech-to-text service. Needs a model file (GGUF) mounted at SPEECH_MODEL_PATH,
# and /dev/dri passed in to run on an AMD or Intel GPU.
FROM registry.fedoraproject.org/fedora:44 AS base
RUN dnf -y install --setopt=install_weak_deps=False \
        libgomp \
        mesa-vulkan-drivers \
        python3 \
        python3-pip \
        vulkan-loader \
    && dnf clean all
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# docker build --target test: lints and runs the tests.
FROM base AS test
COPY requirements-dev.txt .
RUN pip install --no-cache-dir -r requirements-dev.txt
COPY . .
RUN ruff check . && ruff format --check . && python3 -m pytest -q

FROM base
COPY yap_speech yap_speech
# Mesa keeps compiled shaders here.
ENV XDG_CACHE_HOME=/tmp/cache PYTHONUNBUFFERED=1
USER 1000:1000
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s \
    CMD ["python3", "-c", "import os, urllib.request as u; u.urlopen(f\"http://127.0.0.1:{os.environ.get('SPEECH_PORT') or 8090}/health\", timeout=4)"]
CMD ["python3", "-m", "yap_speech"]
