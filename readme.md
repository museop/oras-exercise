# ORAS-EXERCISE

## ORAS 설치 (macOS Apple silicon)

https://oras.land/docs/installation/
```sh
VERSION="1.3.0"
curl -LO "https://github.com/oras-project/oras/releases/download/v${VERSION}/oras_${VERSION}_darwin_arm64.tar.gz"
mkdir -p oras-install/
tar -zxf oras_${VERSION}_*.tar.gz -C oras-install/
sudo mv oras-install/oras /usr/local/bin/
rm -rf oras_${VERSION}_*.tar.gz oras-install/
```

## 예제: 로컬 오픈소스 레지스트리에 번들 저장하기

### 1단계: 로컬 레지스트리 실행
먼저 터미널에서 Docker registry 컨테이너를 실행합니다.

```sh
# Docker 공식 레지스트리 이미지를 받아 실행합니다.
# 5000번 포트로 레지스트리 서비스가 열립니다.
$ docker run -d -p 5000:5000 --name my-local-registry registry:2

Unable to find image 'registry:2' locally
...
Status: Downloaded newer image for registry:2
[Container ID]
```

이제 localhost:5000 주소로 접근할 수 있는 OCI 레지스트리가 내 컴퓨터에서 실행 중입니다.

### 2단계: 아티팩트 번들 준비
이전과 같이 .tar 파일, docker-compose.yaml, 설정 파일을 준비합니다. (여기서는 alpine 이미지를 .tar로 저장해 보겠습니다.)

```sh
# 1. 실제 이미지 .tar 파일 생성
$ docker save -o my-app.tar alpine:latest

# 2. 구성 파일 생성
$ echo "version: '3.8'" > docker-compose.yaml
$ echo '{"db_host": "local.db"}' > config.local.json

# 3. 파일 확인
$ ls -lh
total 6.0M
-rw-r--r-- 1 user user  36B Nov 17 11:40 config.local.json
-rw-r--r-- 1 user user  19B Nov 17 11:40 docker-compose.yaml
-rw-r--r-- 1 user user 5.9M Nov 17 11:40 my-app.tar
```

### 3단계: ORAS로 로컬 레지스트리에 Push
localhost:5000 레지스트리에 my-app-bundle이라는 이름으로 아티팩트를 푸시합니다.

중요: 이 레지스트리는 HTTPS가 아닌 HTTP를 사용하므로, ORAS에 --insecure 플래그를 추가해야 합니다.
```sh
$ oras push --insecure localhost:5000/my-app-bundle:v1.0.0-local \
    my-app.tar:application/x-tar \
    docker-compose.yaml:application/x-yaml \
    config.local.json:application/json

Uploading e23c3c13b331 my-app.tar
Uploading 87123aa04faf docker-compose.yaml
Uploading 1ab23cd45efg config.local.json
Pushed localhost:5000/my-app-bundle:v1.0.0-local
Digest: sha256:cccccdddddeeeee...
```

성공했습니다! 이제 my-local-registry 컨테이너 내부에 이 파일들이 OCI 아티팩트 형식으로 저장되었습니다.

### 4단계: ORAS로 로컬 레지스트리에서 Pull (검증)
깨끗한 디렉터리에서 방금 푸시한 번들을 다시 PULL 받아봅니다.

```sh
# 검증을 위해 새 디렉터리 생성
$ mkdir test_pull
$ cd test_pull

# PULL 실행 (마찬가지로 --insecure 필요)
$ oras pull --insecure localhost:5000/my-app-bundle:v1.0.0-local

Pulled localhost:5000/my-app-bundle:v1.0.0-local
Digest: sha256:cccccdddddeeeee...

# 파일 확인
$ ls -lh
total 6.0M
-rw-r--r-- 1 user user  36B Nov 17 11:42 config.local.json
-rw-r--r-- 1 user user  19B Nov 17 11:42 docker-compose.yaml
-rw-r--r-- 1 user user 5.9M Nov 17 11:42 my-app.tar
```

모든 파일이 완벽하게 다운로드되는 것을 확인할 수 있습니다.

### 5단계: 정리 (로컬 레지스트리 종료)
테스트가 끝났으면 로컬 레지스트리 컨테이너를 중지하고 삭제합니다.

```sh
$ docker stop my-local-registry
$ docker rm my-local-registry
```