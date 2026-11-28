local base = import 'devcontainer.json';
local personal = import '../personal/devcontainer.personal.json';

local mergePatchExt = import './mergePatchExt.libsonnet';

// `.devcontainer/fullstack/devcontainer.json`をbaseにすると、
// 成果物（`.devcontainer/personal/devcontainer.json`）からの`compose.devcontainer.yaml`へのパス指定が壊れるため、
// 生成先の成果物（`.devcontainer/personal/devcontainer.json`）基準でのパスを生成する。
local baseDirFromOutput = '../fullstack/';
local rebasePath(path) = 
    if std.startsWith(path, './') then baseDirFromOutput + path[2:] // カレントディレクトリのファイルを指定している場合、`compose.devcontainer.yaml`の配置場所であるbaseDirFromOutputに差し替え
    else path;
local rebasedDockerComposeFile = 
    if std.isArray(base.dockerComposeFile) then [ rebasePath(path) for path in base.dockerComposeFile]
    else rebasePath(base.dockerComposeFile);

mergePatchExt(base, personal, ["customizations.vscode.extensions"]) + {dockerComposeFile: rebasedDockerComposeFile}
