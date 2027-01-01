# Serving autocomplete from the local trie

Set APP_CACHE_LOCAL_READS=true to return the immutable top ten from the current index generation. Both suggest and trending return X-Cache LOCAL for this path. The default remains the existing Redis path. Redis connections are still initialized. Local mode skips lookup, serialization to Redis and decoding on hits. It reflects each replica's own snapshot, so different replicas can briefly serve different results during a rebuild.

## HTTP benchmark

Each run used 200 concurrent closed-loop clients, 300 uniformly cycled prefixes, 30,000 warmups and 150,000 timed GETs to /api/suggest. The driver checks status and compares each response against a reference. It validates ten descending scores and matching prefixes when building the reference. The reference SHA-256 was identical in all twelve runs. The corpus consists of 300,000 generated query strings, with 1,000 completions for each test prefix.

|Mode|Measured requests|Median requests/s|Median of run p95 latencies|
|---|---:|---:|---:|
|Redis first|900,000|6,289|55.9 ms|
|Local trie|900,000|11,552|31.3 ms|

[Individual runs](local-results.txt) include both warmup and measurement. Throughput varied on this shared ARM64 machine. Both modes used the same four CPU cores sequentially. The Go client used four other cores. The benchmark measures direct, warm, read-only HTTP on loopback with one local Redis 7 node and PostgreSQL 16. It excludes nginx, ingestion, index rebuilds and network distance.

## Reproduction

Use a disposable empty database with db/migration/V1 applied. Seed it with the following SQL.

    INSERT INTO queries
    SELECT 'item'||lpad(i::text,6,'0'), (i*721::bigint)%300007, i%109
    FROM generate_series(0,299999) i;
    ANALYZE queries;

Build with JDK 21 and configure the database and Redis environment as in the main README. Start two suggestion services with the same dataset, one per terminal. Wait for each to index 300,000 queries.

    ./gradlew :suggestion-service:bootJar
    java -Xmx1800m -XX:ActiveProcessorCount=4 -jar suggestion-service/build/libs/suggestion-service-0.1.0.jar --server.address=127.0.0.1 --server.port=35821 --app.builder.rebuild-interval-ms=3600000 --app.cache.local-reads=false
    java -Xmx1800m -XX:ActiveProcessorCount=4 -jar suggestion-service/build/libs/suggestion-service-0.1.0.jar --server.address=127.0.0.1 --server.port=35822 --app.builder.rebuild-interval-ms=3600000 --app.cache.local-reads=true

Run the driver with Go 1.25. The original baseline was commit 85f0634.

    go build -o /tmp/lookup load-test/local.go
    for port in 35822 35821 35821 35822 35822 35821 35821 35822 35822 35821 35821 35822; do /tmp/lookup "$port"; done
