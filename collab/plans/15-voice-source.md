# C · 开发端开源中文语音试制

2026-12-13。用户选择本地开源模型预生成，播放器仍按[语音方案](14-voice.md)处理。仅在开发机离线试制，不向玩家下发模型或合成环境。没有调用付费服务、克隆真人声线或上传生成音频。下列授权结论限于公开页面。

| 候选 | 代码及权重 | 依据与限制 |
| --- | --- | --- |
| Kokoro v1.1 zh | [代码](https://github.com/hexgrad/kokoro/blob/main/LICENSE)及[模型卡](https://huggingface.co/hexgrad/Kokoro-82M-v1.1-zh/blob/01e7505bd6a7a2ac4975463114c3a7650a9f7218/README.md)标注 Apache 2.0 | 82M 参数，作者说明中文数据来自龙猫数据，增加 100 名中文说话人。该说明不等于逐个说话人同意在商业语音包中使用其声音。仅作首轮试听 |
| MeloTTS Chinese | [代码](https://github.com/myshell-ai/MeloTTS/blob/main/LICENSE)与[模型卡](https://huggingface.co/myshell-ai/MeloTTS-Chinese/blob/af5d207a364ea4208c6f589c89f57f88414bdd16/README.md)标注 MIT | 模型卡给出 CPU 示例，商用说明针对库。未测发音、资源和输出权利 |
| Qwen3-TTS 0.6B CustomVoice | [代码](https://github.com/QwenLM/Qwen3-TTS/blob/main/LICENSE)与[模型卡](https://huggingface.co/Qwen/Qwen3-TTS-12Hz-0.6B-CustomVoice/blob/85e237c12c027371202489a0ec509ded67b5e4b5/README.md)标注 Apache 2.0 | 模型卡列出 9 种音色并给出 CUDA 示例。未测 CPU 性能或风格控制效果 |

## 实测与复核

采用 [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/blob/master/LICENSE) 2.0.4、Python 3.12、NumPy 2.5.5，Linux 容器 CPU 配额 2 核，使用 2 线程。下载[量化转换包](https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/kokoro-int8-multi-lang-v1_1.tar.bz2)，147052523 字节。SHA-256 与 GitHub Release 提供值一致，259c9c8bc906d6078e4e0570421885dabb68b539c2f970fcbb890a58eeaf3e9c。使用包内模型、voices.bin、tokens.txt、中文词典和 espeak-ng-data，语言 zh。该转换包包含 Apache 2.0 许可文本，不据此推定所有第三方依赖采用相同许可证。

按[声线表](https://k2-fsa.github.io/sherpa/onnx/tts/all/Chinese-English/kokoro-multi-lang-v1_1.html)取 3 号 zf_001 与 72 号 zm_034，各生成「小龙还有三十秒刷新」「我方优势收窄」「这波四个助攻，漂亮！」。首轮语速 1.05，模型初始化 1.05 秒，六句各耗时 2.06 至 3.17 秒，单句长度 1.56 至 2.40 秒，Python 进程峰值常驻约 374 MiB。数据仅涵盖本批开发端，不代表 Windows 玩家端。24 kHz 单声道，按 40 kbps Opus 粗估，100 条两秒短句约 1 MB，未计容器、清单和下载开销。最终编码需确认播放器兼容性。

第二轮语速 1.0，前两句改为「小龙将在三十秒后刷新」「我方领先的差距缩小了」，第三句不变。单句长度 2.10 至 2.76 秒。用本地 Paraformer 中文小模型 2024-03-09 转写两轮音频作初筛。3 号第二轮「小龙」被识别成「骁龙」，72 号两轮均出现「叫龙」。识别器本身会误判，不能据此直接给发音打分。优先听辨数字、首字、游戏术语与语气，正式使用前还需人工复听。试听交付使用 MP3，与估算体积的 Opus 不同。

## 发布边界

生成文件仅供项目内试听。模型、推理代码、语音素材和生成音频的使用范围分别核对。上述页面不足以独立确认具体中文音色可用于对外下载的游戏助手语音包。公开分发前核验音色来源、输出分发许可和适用的合成内容标识要求，保留授权证据与版本，避免使用可识别个人的仿声。没有清晰权利依据的音色不放入正式语音包。未确定最终模型及音色。
