# Календарь в Minikube

Чарт создаёт три Deployment, три Service, ConfigMap и опциональный Ingress.
Для PostgreSQL и RabbitMQ используются внешние адреса, доступные из подов.
В пустой базе примените по порядку все файлы migrations/*.sql. Подготовьте
переменные CALENDAR_DSN и CALENDAR_AMQP с адресами сервисов и учётными данными.
Не используйте localhost для внешних сервисов.

```sh
minikube start
minikube addons enable ingress
docker compose -f deployments/docker-compose.yaml build
for image in calendar calendar-scheduler calendar-sender; do
  minikube image load "$image:local"
done
kubectl create secret generic calendar-connections \
  --from-literal=CALENDAR_DSN="$CALENDAR_DSN" \
  --from-literal=CALENDAR_AMQP="$CALENDAR_AMQP"
helm lint . --strict
helm upgrade --install otus . --wait --timeout 5m
kubectl get deployments,pods,services,ingress
kubectl port-forward service/otus-api 8080:8080 9090:9090
```

Проверьте GET http://localhost:8080/ во втором терминале.
Ingress обслуживает HTTP API с заголовком Host calendar.local.
Порты планировщика и рассыльщика доступны внутри кластера для проверки работоспособности.
Чтобы отключить Ingress, добавьте --set ingress.enabled=false.
Для удаления ресурсов чарта используйте helm uninstall otus.
Secret и внешние сервисы управляются отдельно.

## Проверка в GitHub Actions

[Развёртывание в Minikube](https://github.com/daliaflog/ivanitsyna/actions/runs/49951564137)
на временной Linux-машине с Kubernetes 1.32.0. Все три Deployment готовы.
PostgreSQL и RabbitMQ запущены в этом же кластере. HTTP-запрос через прокси
Kubernetes вернул Hello, world! Внешняя маршрутизация через Ingress отдельно не проверялась.

![Статус Minikube, узла, приложений, сервисов и ответ HTTP](minikube.png)
