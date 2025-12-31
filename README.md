# cti2

arkada tor çalıştığından emin olun.

## Kullanım

> go mod init  
> go mod tidy  
> go run main.go <onion.site>  

http responseları sitenin ismi ve datetime ile adlı dosyaya, çıtkılar output_datetime.log içine, çalışma dizinine kayıt edilir.


input dosyası basit yaml dosyası olmalı. "- " ile listelenmiş onion linklerinden daha karmaşık bir dosya kullanmayınız.

