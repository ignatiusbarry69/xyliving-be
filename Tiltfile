# Load helm support extension
load('ext://helm_resource', 'helm_resource')
# Load the restart_process extension
load('ext://restart_process', 'docker_build_with_restart')

# Redis (via Helm)
helm_resource(
  name='redis',
  chart='bitnami/redis',
  flags=[
    '--set', 'auth.enabled=false',
    '--set', 'master.persistence.enabled=false',
  ],
  labels="infra"
)

k8s_yaml('./infra/development/k8s/msg-broker-deployment.yaml')
k8s_resource(
  'rabbitmq',
  port_forwards=15672,
  labels="infra"
)

k8s_yaml('./infra/development/k8s/auth-db-statefulset.yaml')
k8s_resource('auth-postgres', port_forwards=5432, labels="infra")

k8s_yaml('./infra/development/k8s/auth-db-initjob.yaml')
k8s_resource(
    'auth-db-init',
    resource_deps=['auth-postgres'],  # wait for postgres
    trigger_mode=TRIGGER_MODE_MANUAL,  # don't auto rerun
    auto_init=False,  # don't run on every tilt up
    labels="bootstrap"
)

local_resource(
    'auth-migrate-up',
    cmd='goose -dir ./services/auth-service/migrations postgres "postgres://auth_service:vitomyidol@localhost:5432/auth_db?sslmode=disable" up',
    resource_deps=['auth-postgres'], 
    trigger_mode=TRIGGER_MODE_MANUAL,
    auto_init=False,  # don't run on every tilt up
    labels="bootstrap"
)

local_resource(
    'auth-migrate-down',
    cmd='goose -dir ./services/auth-service/migrations postgres "postgres://auth_service:vitomyidol@localhost:5432/auth_db?sslmode=disable" down-to 0',
    resource_deps=['auth-postgres'], 
    trigger_mode=TRIGGER_MODE_MANUAL,
    auto_init=False,  # don't run on every tilt up
    labels="bootstrap"
)
### K8s Config ###

# Uncomment to use secrets
# k8s_yaml('./infra/development/k8s/secrets.yaml')

k8s_yaml('./infra/development/k8s/app-config.yaml')

### End of K8s Config ###
### API Gateway ###

gateway_compile_cmd = 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/api-gateway ./services/api-gateway/cmd/main.go'
if os.name == 'nt':
  gateway_compile_cmd = './infra/development/docker/api-gateway-build.bat'

local_resource(
  'api-gateway-compile',
  gateway_compile_cmd,
  deps=['./services/api-gateway', './shared'], labels="compiles")


docker_build_with_restart(
  'xyliving-be/api-gateway',
  '.',
  entrypoint=['/app/build/api-gateway'],
  dockerfile='./infra/development/docker/api-gateway.Dockerfile',
  only=[
    './build/api-gateway',
    './shared',
  ],
  live_update=[
    sync('./build', '/app/build'),
    sync('./shared', '/app/shared'),
  ],
)

k8s_yaml('./infra/development/k8s/api-gateway-deployment.yaml')
k8s_resource('api-gateway', port_forwards=8081,
             resource_deps=['api-gateway-compile', 'redis'], labels="services")
### End of API Gateway ###
### Auth Service ###

auth_compile_cmd = 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/auth-service ./services/auth-service/cmd/main.go'
if os.name == 'nt':
  auth_compile_cmd = './infra/development/docker/auth-build.bat'

local_resource(
  'auth-service-compile',
  auth_compile_cmd,
  deps=['./services/auth-service', './shared'], labels="compiles")

docker_build_with_restart(
  'xyliving-be/auth-service',
  '.',
  entrypoint=['/app/build/auth-service'],
  dockerfile='./infra/development/docker/auth-service.Dockerfile',
  only=[
    './build/auth-service',
    './shared',
  ],
  live_update=[
    sync('./build', '/app/build'),
    sync('./shared', '/app/shared'),
  ],
)

k8s_yaml('./infra/development/k8s/auth-service-deployment.yaml')
k8s_resource('auth-service', resource_deps=['auth-service-compile', 'rabbitmq', 'auth-postgres'], labels="services")

## End of auth Service ###

### Mailer Service ###

mailer_compile_cmd = 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/mailer-service ./services/mailer-service/cmd/main.go'
if os.name == 'nt':
  mailer_compile_cmd = './infra/development/docker/mailer-build.bat'

local_resource(
  'mailer-service-compile',
  mailer_compile_cmd,
  deps=['./services/mailer-service', './shared'], labels="compiles")

docker_build_with_restart(
  'xyliving-be/mailer-service',
  '.',
  entrypoint=['/app/build/mailer-service'],
  dockerfile='./infra/development/docker/mailer-service.Dockerfile',
  only=[
    './build/mailer-service',
    './shared',
  ],
  live_update=[
    sync('./build', '/app/build'),
    sync('./shared', '/app/shared'),
  ],
)

k8s_yaml('./infra/development/k8s/mailer-service-deployment.yaml')
k8s_resource('mailer-service', resource_deps=['mailer-service-compile', 'rabbitmq'], labels="services")

## End of mailer Service ###
