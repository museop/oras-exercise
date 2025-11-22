package main

import (
	"context"
	"fmt"

	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content/file"
	"oras.land/oras-go/v2/registry/remote"
)

func main() {
	// 1. 다운로드할 아티팩트 참조 주소
	ref := "localhost:6000/my-app-bundle:v1.0.0-local"
	ctx := context.Background()

	// 2. 아티팩트를 저장할 로컬 파일 스토어 생성
	fs, err := file.New("./test_pull")
	if err != nil {
		panic(err)
	}
	defer fs.Close()

	// 3. 원격 레지스트리 연결 설정
	repo, err := remote.NewRepository(ref)
	if err != nil {
		panic(err)
	}

	// (옵션) HTTP 레지스트리 사용 시  (TLS 비활성화가 필요한 경우)
	repo.PlainHTTP = true

	// 4. 아티팩트 다운로드 (Copy)
	fmt.Printf("Downloading artifact from %s...\n", ref)
	desc, err := oras.Copy(ctx, repo, repo.Reference.Reference, fs, repo.Reference.Reference, oras.DefaultCopyOptions)
	if err != nil {
		panic(err)
	}

	// 5. 다운로드 완료 메시지 출력
	fmt.Printf("Artifact downloaded successfully: %s\n", desc.Digest.String())
	fmt.Printf("Digest: %s\n", desc.Digest)

}
