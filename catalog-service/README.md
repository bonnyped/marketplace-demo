# Сервис каталога

Управляет товарами и категориями через HTTP API и хранит их в PostgreSQL. Сервис заказов получает сведения о товарах и их цены через gRPC.

- [Контракт gRPC](api/grpc/catalog/v1/catalog.proto)
- [Логика работы с товарами](internal/app/service/product/product.go) и [тесты](internal/app/service/product/product_test.go)
- [Миграции PostgreSQL](migration/postgres)

Для запуска всех сервисов используйте [инструкцию в корне](../README.md#запуск).
