package pkg

import (
	"backend/settings"
	"fmt"
	"os"
	"path/filepath"

	shell "github.com/ipfs/go-ipfs-api"
)

// sh 是一个全局的 IPFS shell 客户端
var sh *shell.Shell // ipfs api

func InitIpfs() {
	sh = shell.NewShell(fmt.Sprintf("%s:%d", settings.Conf.Ipfs.Host, settings.Conf.Ipfs.Port))
}

// IpfsAdd 将文件添加到 IPFS
func IpfsAdd(filename string) (string, error) {
	filePath := fmt.Sprintf("./files/uploadfiles/%v", filename)
	// 确保上传文件的目录存在，虽然这个函数当前只是打开文件，但良好的实践是检查
	uploadDir := filepath.Dir(filePath)
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		err := os.MkdirAll(uploadDir, 0755) // 0755 表示用户读写执行，组和其他用户只读执行
		if err != nil {
			return "", fmt.Errorf("failed to create upload directory %s: %v", uploadDir, err)
		}
	}

	ipfsfile, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file %s for IPFS add: %v", filePath, err)
	}
	defer ipfsfile.Close()

	cid, err := sh.Add(ipfsfile)
	if err != nil {
		return "", fmt.Errorf("ipfs add file failed, err:%v", err)
	}
	return cid, nil
}

// IpfsGet 从 IPFS 获取文件
func IpfsGet(cid string, filename string) error {
	downloadPath := fmt.Sprintf("./files/downloadfiles/%v", filename)
	downloadDir := filepath.Dir(downloadPath) // 获取下载文件的目录部分

	// 1. 确保下载目录存在
	// os.MkdirAll 会创建所有必要的父目录，如果目录已存在则不会报错
	err := os.MkdirAll(downloadDir, 0755) // 0755 是一个常用的权限，表示用户读写执行，组和其他用户只读执行
	if err != nil {
		return fmt.Errorf("failed to create download directory %s, err:%v", downloadDir, err)
	}

	// 2. 调用 sh.Get 将文件下载到指定路径
	err = sh.Get(cid, downloadPath)
	if err != nil {
		fmt.Printf("err:%v\n", err) // 打印原始错误，方便调试
		return fmt.Errorf("ipfs get file failed, err:%v", err)
	}
	fmt.Printf("Successfully downloaded CID %s to %s\n", cid, downloadPath)
	return nil
}

// 示例用法（可以在 main 函数中调用）
/*
func main() {
	// 1. 测试上传
	// 假设你有一个文件在 ./files/uploadfiles/mytestfile.txt
	// 或者创建一个用于测试：
	uploadTestFile := "./files/uploadfiles/mytestfile.txt"
	os.MkdirAll(filepath.Dir(uploadTestFile), 0755)
	os.WriteFile(uploadTestFile, []byte("This is a test file for IPFS upload."), 0644)

	fmt.Println("--- Testing IpfsAdd ---")
	testCID, err := IpfsAdd("mytestfile.txt")
	if err != nil {
		fmt.Printf("Upload failed: %v\n", err)
		return
	}
	fmt.Printf("Uploaded successfully. CID: %s\n", testCID)

	// 2. 测试下载
	fmt.Println("\n--- Testing IpfsGet ---")
	downloadFileName := "downloaded_mytestfile.txt"
	err = IpfsGet(testCID, downloadFileName)
	if err != nil {
		fmt.Printf("Download failed: %v\n", err)
		return
	}
	fmt.Printf("Download completed.\n")

	// 验证下载文件内容
	downloadedContent, _ := os.ReadFile(fmt.Sprintf("./files/downloadfiles/%s", downloadFileName))
	fmt.Printf("Downloaded content: %s\n", string(downloadedContent))

	// 清理测试文件和目录（可选）
	// os.Remove(uploadTestFile)
	// os.Remove(fmt.Sprintf("./files/downloadfiles/%s", downloadFileName))
	// os.RemoveAll("./files/uploadfiles")
	// os.RemoveAll("./files/downloadfiles")
}
*/
