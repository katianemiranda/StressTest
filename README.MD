## Comando para executar via docker
## Parametros:
##    URL : url para teste
##    requests: Quantidade de requisição
##    concurrency: Quantidade de execuções simultâneas
##

docker run stresstest --url=http://google.com --requests=100 --concurrency=10