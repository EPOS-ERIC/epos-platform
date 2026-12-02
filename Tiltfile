docker_compose('docker/local/docker-compose.yaml')
docker_prune_settings(disable=False, max_age_mins=1, num_builds=1)

docker_build('epos-otel-lgtm-dev:local', 'docker/local', dockerfile='docker/local/Dockerfile.lgtm.local', only=['Dockerfile.lgtm.local'])

docker_build(
    'epos-orchestrator-dev:local',
    '.',
    dockerfile='services/orchestrator/Dockerfile.local',
    only=[
        'services/orchestrator',
        'packages/go/apperror',
        'packages/go/logging',
        'packages/go/observability',
		'packages/protobuf',
        'packages/scripts/epos-banner.sh',
        'docker/local/orchestrator-config.yaml',
    ],
	ignore=[
        'services/orchestrator/.hypothesis',
    ],
    live_update=[
        sync('services/orchestrator', '/workspace/services/orchestrator'),
        sync('packages/go/apperror', '/workspace/packages/go/apperror'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/protobuf', '/workspace/packages/protobuf'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        sync('docker/local/orchestrator-config.yaml', '/workspace/docker/local/orchestrator-config.yaml'),
        restart_container(),
    ],
)

docker_build(
    'epos-scientific-metadata-dev:local',
    '.',
    dockerfile='services/scientific-metadata/Dockerfile.local',
    only=[
        'services/scientific-metadata',
        'packages/go/apperror',
        'packages/go/grpcserver',
        'packages/go/logging',
        'packages/go/observability',
        'packages/go/postgres',
        'packages/protobuf',
        'packages/scripts/epos-banner.sh',
    ],
    ignore=[
        'services/scientific-metadata/db/sqlc',
    ],
    live_update=[
        sync('services/scientific-metadata', '/workspace/services/scientific-metadata'),
        sync('packages/go/apperror', '/workspace/packages/go/apperror'),
        sync('packages/go/grpcserver', '/workspace/packages/go/grpcserver'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/protobuf', '/workspace/packages/protobuf'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/go/postgres', '/workspace/packages/go/postgres'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        restart_container(),
    ],
)

docker_build(
    'epos-portal-configurator-dev:local',
    '.',
    dockerfile='services/portal-configurator/Dockerfile.local',
    only=[
        'services/portal-configurator',
        'packages/go/apperror',
        'packages/go/grpcserver',
        'packages/go/logging',
        'packages/go/observability',
        'packages/go/postgres',
        'packages/protobuf',
        'packages/scripts/epos-banner.sh',
    ],
    live_update=[
        sync('services/portal-configurator', '/workspace/services/portal-configurator'),
        sync('packages/go/apperror', '/workspace/packages/go/apperror'),
        sync('packages/go/grpcserver', '/workspace/packages/go/grpcserver'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/go/postgres', '/workspace/packages/go/postgres'),
        sync('packages/protobuf', '/workspace/packages/protobuf'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        restart_container(),
    ],
)

docker_build(
    'epos-converter-dev:local',
    '.',
    dockerfile='services/converter/Dockerfile.local',
    only=[
        'services/converter',
        'packages/go/apperror',
        'packages/go/grpcserver',
        'packages/go/logging',
        'packages/go/observability',
        'packages/go/postgres',
        'packages/protobuf',
        'packages/scripts/epos-banner.sh',
    ],
    live_update=[
        sync('services/converter', '/workspace/services/converter'),
        sync('packages/go/apperror', '/workspace/packages/go/apperror'),
        sync('packages/go/grpcserver', '/workspace/packages/go/grpcserver'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/go/postgres', '/workspace/packages/go/postgres'),
        sync('packages/protobuf', '/workspace/packages/protobuf'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        restart_container(),
    ],
)

docker_build(
    'epos-data-accessor-dev:local',
    '.',
    dockerfile='services/data-accessor/Dockerfile.local',
    only=[
        'services/data-accessor',
        'packages/go/apperror',
        'packages/go/grpcserver',
        'packages/go/logging',
        'packages/go/observability',
        'packages/go/postgres',
        'packages/protobuf',
        'packages/scripts/epos-banner.sh',
    ],
    live_update=[
        sync('services/data-accessor', '/workspace/services/data-accessor'),
        sync('packages/go/apperror', '/workspace/packages/go/apperror'),
        sync('packages/go/grpcserver', '/workspace/packages/go/grpcserver'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/go/postgres', '/workspace/packages/go/postgres'),
        sync('packages/protobuf', '/workspace/packages/protobuf'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        restart_container(),
    ],
)

docker_build(
    'epos-oss-aai-dev:local',
    '.',
    dockerfile='services/oss-aai-service/Dockerfile.local',
    only=[
        'services/oss-aai-service',
        'packages/go/logging',
        'packages/go/observability',
        'packages/scripts/epos-banner.sh',
    ],
    ignore=[
        'services/oss-aai-service/data',
    ],
    live_update=[
        sync('services/oss-aai-service', '/workspace/services/oss-aai-service'),
        sync('packages/go/logging', '/workspace/packages/go/logging'),
        sync('packages/go/observability', '/workspace/packages/go/observability'),
        sync('packages/scripts/epos-banner.sh', '/usr/local/bin/epos-banner.sh'),
        restart_container(),
    ],
)

docker_build(
    'epos-platform-legacy-dev:local',
    '.',
    dockerfile='apps/platform-legacy/Dockerfile.local',
    only=[
        'apps/platform-legacy',
        'packages/scripts/epos-banner.sh',
    ],
    ignore=[
        'apps/platform-legacy/.angular',
        'apps/platform-legacy/cypress',
        'apps/platform-legacy/dist',
        'apps/platform-legacy/node_modules',
    ],
    live_update=[
        sync('apps/platform-legacy/src', '/workspace/apps/platform-legacy/src'),
    ],
)

docker_build(
    'epos-backoffice-dev:local',
    '.',
    dockerfile='apps/backoffice/Dockerfile.local',
    only=[
        'apps/backoffice',
        'packages/scripts/epos-banner.sh',
    ],
    ignore=[
        'apps/backoffice/.angular',
        'apps/backoffice/dist',
        'apps/backoffice/node_modules',
    ],
    live_update=[
        sync('apps/backoffice/src', '/workspace/apps/backoffice/src'),
        sync('apps/backoffice/public', '/workspace/apps/backoffice/public'),
        sync('apps/backoffice/generated', '/workspace/apps/backoffice/generated'),
    ],
)

local_resource(
    'protobuf-codegen-image',
    cmd='docker build -f packages/protobuf/Dockerfile.codegen -t epos-protobuf-codegen:1.75.0 packages/protobuf',
    deps=['packages/protobuf/Dockerfile.codegen'],
    labels=['3.codegen'],
)

local_resource(
    'protobuf-codegen',
    cmd='''docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
        -v "$(pwd)/packages/protobuf:/workspace:ro" \
        -v "$(pwd)/packages/protobuf/gen:/workspace/gen" \
        -w /workspace epos-protobuf-codegen:1.75.0 generate''',
    deps=[
        'packages/protobuf/configuration',
        'packages/protobuf/converter',
        'packages/protobuf/data_accessor',
        'packages/protobuf/scientific_metadata',
        'packages/protobuf/third_party/protovalidate',
        'packages/protobuf/buf.yaml',
        'packages/protobuf/buf.gen.yaml',
    ],
    resource_deps=['protobuf-codegen-image'],
    labels=['3.codegen'],
)

local_resource(
    'orchestrator-codegen',
    cmd='''mkdir -p "$HOME/.cache/epos-tilt-codegen" && docker run --rm --user "$(id -u):$(id -g)" \
        -e HOME=/tmp -e GOMODCACHE=/cache/mod -e GOCACHE=/cache/build \
        -v "$HOME/.cache/epos-tilt-codegen:/cache" \
        -v "$(pwd):/workspace:ro" \
        -v "$(pwd)/services/orchestrator/gen:/workspace/services/orchestrator/gen" \
        -w /workspace/services/orchestrator golang:1.27-alpine go generate .''',
    deps=[
        'services/orchestrator/docs/openapi.yaml',
        'services/orchestrator/.ogen.yml',
        'services/orchestrator/generate.go',
        'services/orchestrator/go.mod',
        'services/orchestrator/go.sum',
    ],
    labels=['3.codegen'],
)

for service in ['scientific-metadata', 'data-accessor', 'portal-configurator', 'converter']:
    local_resource(
        service + '-sqlc',
        cmd='''mkdir -p "$HOME/.cache/epos-tilt-codegen" && docker run --rm --user "$(id -u):$(id -g)" \
            -e HOME=/tmp -e GOMODCACHE=/cache/mod -e GOCACHE=/cache/build \
            -v "$HOME/.cache/epos-tilt-codegen:/cache" \
            -v "$(pwd):/workspace:ro" \
            -v "$(pwd)/services/{service}/db/sqlc:/workspace/services/{service}/db/sqlc" \
            -w /workspace/services/{service} golang:1.27-alpine go generate ./db'''.format(service=service),
        deps=[
            'services/' + service + '/db/queries',
            'services/' + service + '/db/migrations',
            'services/' + service + '/sqlc.yaml',
            'services/' + service + '/go.mod',
            'services/' + service + '/go.sum',
        ],
        labels=['3.codegen'],
    )

local_resource(
    'backoffice-codegen',
    cmd='''docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
        -v "$(pwd):/repo:ro" \
        -v "$(pwd)/apps/backoffice/generated:/output" \
        node:26 sh -c '
            mkdir -p /tmp/workspace/apps/backoffice /tmp/workspace/services/orchestrator/docs &&
            cp /repo/apps/backoffice/Makefile /repo/apps/backoffice/package.json /repo/apps/backoffice/pnpm-lock.yaml /repo/apps/backoffice/pnpm-workspace.yaml /repo/apps/backoffice/openapi-codegen.config.ts /tmp/workspace/apps/backoffice/ &&
            cp /repo/services/orchestrator/docs/openapi.yaml /tmp/workspace/services/orchestrator/docs/ &&
            cd /tmp/workspace/apps/backoffice && ln -s /output generated &&
            make PNPM="npx --yes pnpm@11.24.0" install generate
        ' ''',
    deps=[
        'services/orchestrator/docs/openapi.yaml',
        'apps/backoffice/openapi-codegen.config.ts',
        'apps/backoffice/Makefile',
        'apps/backoffice/package.json',
        'apps/backoffice/pnpm-lock.yaml',
        'apps/backoffice/pnpm-workspace.yaml',
    ],
    labels=['3.codegen'],
)

dc_resource('data-accessor-db', labels=['5.infra'])
dc_resource('scientific-metadata-db', labels=['5.infra'])
dc_resource('portal-configurator-db', labels=['5.infra'])
dc_resource('converter-db', labels=['5.infra'])
dc_resource('data-accessor-service', labels=['1.services'], resource_deps=['data-accessor-db', 'protobuf-codegen', 'data-accessor-sqlc'])
dc_resource('oss-aai-service', labels=['1.services'])
dc_resource('orchestrator-service', labels=['1.services'], resource_deps=['protobuf-codegen', 'orchestrator-codegen'])
dc_resource('scientific-metadata-service', labels=['1.services'], resource_deps=['scientific-metadata-db', 'protobuf-codegen', 'scientific-metadata-sqlc'])
dc_resource('portal-configurator-service', labels=['1.services'], resource_deps=['portal-configurator-db', 'protobuf-codegen', 'portal-configurator-sqlc'])
dc_resource('converter-service', labels=['1.services'], resource_deps=['converter-db', 'protobuf-codegen', 'converter-sqlc'])
dc_resource('otel-lgtm', labels=['4.observability'])
dc_resource('platform-legacy', labels=['2.apps'])
dc_resource('backoffice', labels=['2.apps'], resource_deps=['backoffice-codegen'])
