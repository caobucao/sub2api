// This order drives the portraits, the footer and the gallery. Crops are [left, top, width] at 1:2.
module.exports = [
  { id:'gpt', name:'GPT', icon:'OpenAI', crop:[341, 0, 393],
    zh:'从日常问答、撰写初稿到理解图像，适合多种任务。', en:'Ask questions, draft text and explore images.' },
  { id:'claude', name:'Claude', icon:'Claude', crop:[282, 21, 419],
    zh:'适合逐段推敲长文、整理资料，也可以一起审阅代码。', en:'Review a long draft, organize research or work through code.' },
  { id:'gemini', name:'Gemini', icon:'Gemini', crop:[430, 470, 700],
    zh:'结合图片和文字提问，梳理图表与文档中的信息。', en:'Bring images and text together to explore charts and documents.' },
  { id:'grok', name:'Grok', icon:'Grok', crop:[257, 0, 487],
    zh:'围绕一个主题发散想法，从不同角度讨论观点。', en:'Brainstorm ideas and explore different perspectives.' },
  { id:'deepseek', name:'Deepseek', source:'DeepSeek', icon:'DeepSeek', crop:[396, 10, 312],
    zh:'适合拆解推理问题、分析程序逻辑和检查计算过程。', en:'Work through reasoning, program logic and calculations.' },
  { id:'glm', name:'GLM', icon:'Zhipu', crop:[253, 63, 506],
    zh:'用自然语言描述需求，生成代码或设计工具调用流程。', en:'Turn a brief into code or design a tool workflow.' },
  { id:'kimi', name:'Kimi', icon:'Kimi', crop:[181, 0, 359],
    zh:'阅读长篇材料，归纳要点，整理成便于比较的提纲。', en:'Read long documents and turn key points into a clear outline.' },
  { id:'minimax', name:'MiniMax', icon:'Minimax', crop:[450, 430, 700],
    zh:'探索对话、语音和多媒体创作的不同表达方式。', en:'Explore dialogue, voice and multimedia ideas.' }
]
