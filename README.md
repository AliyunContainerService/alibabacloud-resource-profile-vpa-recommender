## 本地开发
由于引入了gitlab的内部仓库代码作为依赖，需要提前在本地的配置文件中增加如下内容：

1. 在 `~/.gitconfig` 中增加https转ssh认证协议的配置
```
[url "ssh://git@code.alibaba-inc.com/"]
    insteadOf = https://code.alibaba-inc.com/
```
2. 设置GOPRIVATE=code.alibaba-inc.com

3. 手动拉取下代码仓库进行HostFile的认证

```shell 
 git ls-remote ssh://git@code.alibaba-inc.com/cos/unified-resource-api.git HEAD

```
4. 执行包下载命令
```shell 

go mod tidy 
go mod vendor 
```