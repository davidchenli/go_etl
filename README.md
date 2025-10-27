# go_etl

一個用 Go 撰寫的 HTTP 工具，支援 Docker 打包執行。  
可以指定請求數量、目標網址，並選擇是否輸出每個請求的 JSON log。

---

## 建立 Docker 映像

提供三種組態：

```bash
# 1. 不使用 CGO
docker build -t test-image-cgo0 --build-arg CGO_ENABLED=0 .

# 2. 使用 CGO
docker build -t test-image-cgo1 --build-arg CGO_ENABLED=1 .

# 3. 使用 CGO 並安裝 bind-tools
docker build -t test-image-cgo1-bind --build-arg CGO_ENABLED=1 --build-arg INSTALL_BIND_TOOLS=1 .

```

## 參數說明

| 參數        | 預設值   | 說明                             |
|-----------|-------|--------------------------------|
| `-domain` | (必填)  | 測試目標網址，例如 `http://ifconfig.me` |
| `-n`      | 10000 | 總測試請求數                         |
| `-c`      | 5     | 並發數                            |
| `-d`      | false | 是否輸出每個 request 詳細 JSON log     |

## 執行測試

```bash
docker run --rm <test-image> -domain http://ifconfig.me -n 100 -c 5 -d


