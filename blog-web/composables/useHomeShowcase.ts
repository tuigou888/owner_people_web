export interface Capability {
  title: string
  desc: string
  tags: string[]
}

export interface HomeProject {
  name: string
  kicker: string
  desc: string
  tags: string[]
  span: 'wide' | 'narrow'
  github: string
}

// 配置缺失或解析失败时的兜底内容（与后端默认值保持一致）
export const defaultCapabilities: Capability[] = [
  {
    title: 'AI 工程',
    desc: '大模型应用落地：提示工程、检索增强、数据流水线，把模型能力封装成稳定服务。',
    tags: ['LLM 应用', 'RAG', '数据流水线', 'Python / Go'],
  },
  {
    title: '网络安全',
    desc: 'Web 攻防与比赛实战：漏洞复现、加固脚本、流量回放，习惯从攻击者视角反推防御。',
    tags: ['CTF / AWD', 'Web 安全', '流量分析', '加固脚本'],
  },
  {
    title: '算法研究',
    desc: '量化策略与启发式优化：形态识别、回测框架、群智能算法改进与实验验证。',
    tags: ['量化回测', '形态识别', 'BWO 优化', '论文复现'],
  },
  {
    title: '全栈交付',
    desc: '从数据到界面完整交付：接口设计、缓存与搜索、容器编排与长期运维。',
    tags: ['Go / Gin', 'Vue / Nuxt', 'PostgreSQL', 'Docker'],
  },
]

export const defaultProjects: HomeProject[] = [
  {
    name: '公考 AI 分析平台',
    kicker: 'Go · 数据采集 · 岗位匹配 · LLM 解读',
    desc: '抓取并结构化历年职位与报考数据，做岗位竞争度分析，再由大模型生成可读的选岗建议。',
    tags: ['Go', '数据清洗', 'LLM 应用'],
    span: 'wide',
    github: '',
  },
  {
    name: '缠论量化引擎',
    kicker: 'Python · 笔段划分 · 回测 · 选股',
    desc: '把缠论的笔、线段、中枢规则代码化，输出可回测的信号序列。',
    tags: ['量化', '形态识别'],
    span: 'narrow',
    github: '',
  },
  {
    name: 'bittrend 行情面板',
    kicker: 'Vue · 实时行情 · 趋势可视化',
    desc: '前后端分离的行情趋势面板，聚合多周期数据做趋势对照。',
    tags: ['Vue', '可视化'],
    span: 'narrow',
    github: '',
  },
  {
    name: '仓储管理系统',
    kicker: '全栈 · 入库出库 · 库存盘点',
    desc: '覆盖入库、出库、盘点与库存预警的完整业务闭环，权限与操作留痕齐全。',
    tags: ['业务系统', '权限'],
    span: 'wide',
    github: '',
  },
]

function parseArray<T>(raw: string | undefined, fallback: T[]): T[] {
  if (!raw) return fallback
  try {
    const v = JSON.parse(raw)
    return Array.isArray(v) ? (v as T[]) : fallback
  } catch {
    return fallback
  }
}

/**
 * 首页展示配置：从站点设置读取 JSON，管理端「首页内容」页可修改。
 */
export function useHomeShowcase() {
  const { settings } = useSiteSettings()

  const capabilities = computed<Capability[]>(() => {
    const raw = settings.value?.capabilities
    const list = parseArray<Capability>(raw, defaultCapabilities)
    if (list === defaultCapabilities) return defaultCapabilities
    return list
      .map((c) => ({
        title: typeof c?.title === 'string' ? c.title : '',
        desc: typeof c?.desc === 'string' ? c.desc : '',
        tags: Array.isArray(c?.tags) ? c.tags.filter((t) => typeof t === 'string' && t) : [],
      }))
      .filter((c) => c.title)
  })

  const projects = computed<HomeProject[]>(() => {
    const raw = settings.value?.projects
    const list = parseArray<HomeProject>(raw, defaultProjects)
    if (list === defaultProjects) return defaultProjects
    return list
      .map((p) => ({
        name: typeof p?.name === 'string' ? p.name : '',
        kicker: typeof p?.kicker === 'string' ? p.kicker : '',
        desc: typeof p?.desc === 'string' ? p.desc : '',
        tags: Array.isArray(p?.tags) ? p.tags.filter((t) => typeof t === 'string' && t) : [],
        span: p?.span === 'wide' ? 'wide' : 'narrow',
        github:
          typeof p?.github === 'string' && /^https?:\/\//.test(p.github) ? p.github : '',
      }))
      .filter((p) => p.name)
  })

  const skillsTitle = computed(() => settings.value?.skills_title || '四条能力线')
  const skillsDesc = computed(
    () => settings.value?.skills_desc || '不是罗列技能点，而是我正在持续投入、并能交付产出的方向。',
  )
  const projectsTitle = computed(() => settings.value?.projects_title || '在做的系统')
  const projectsDesc = computed(
    () =>
      settings.value?.projects_desc ||
      '挑四个有代表性的：一个用模型做决策，一个用规则抓形态，一个解决数据呈现，一个跑通业务闭环。',
  )

  return { capabilities, projects, skillsTitle, skillsDesc, projectsTitle, projectsDesc }
}