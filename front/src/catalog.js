import {
  BookOpen, CirclePlay, DownloadCloud,
  Clapperboard, Scissors, Layers, Send, Newspaper, MonitorCog, Download, Box
} from 'lucide-vue-next'

export const categories = {
  core: 'AI核心软件',
  assistance: 'AI辅助软件',
  free: '免费软件'
}

const products = {
  '九届AI智能编导': [Clapperboard, '从选题策划到视频脚本，规划每一段画面和文案。'],
  'AI快剪': [Scissors, '剪辑视频、添加配音，快速完成短视频制作。'],
  'AI裂变': [Layers, '将已有素材重新组合，制作多个版本的短视频。'],
  'AI快手发布': [Send, '将制作好的视频发布到快手。'],
  'AI百家号发布': [Newspaper, '管理百家号内容发布，使用前请检查账号权限。'],
  '换机码': [MonitorCog, '更换电脑时，一次清除已绑定的设备。'],
  'AI采集': [Download, '采集视频素材，整理创作所需的内容。']
}

const cards = { 1: '日卡', 2: '月卡', 3: '年卡', 9: '终身卡' }

const tones = new Map([
  [Clapperboard, 'jade'], [Scissors, 'blue'], [Layers, 'purple'],
  [Send, 'orange'], [Newspaper, 'sky'], [MonitorCog, 'slate'], [Download, 'jade']
])

function external(url) {
  return /^https?:\/\//i.test(url) ? url : ''
}

export function product(app, category) {
  const [icon, summary] = products[app.app_name] || [Box, categories[category]]
  const plans = category === 'free' ? [] : Object.values(app.sub_items || {})
    .sort((a, b) => a.acc_type - b.acc_type)
    .map(item => ({
      ...item,
      once: app.app_name === '换机码',
      label: app.app_name === '换机码' ? '一次性' : cards[item.acc_type] || item.desc
    }))
  // 设备数、有效期只取套餐描述，保留提示里的流量和操作说明。
  const tips = (app.tips || []).map(tip => tip.replace(/^\d+\.\s*/, ''))
    .map(tip => /台电脑|有效期|终身有效/.test(tip)
      ? tip.match(/^(.+?卡).*?(流量.+)$/)?.slice(1).join('') : tip)
    .filter(Boolean)
  return {
    db: app.db_name, tone: tones.get(icon) || 'slate', video: external(app.video_url),
    name: app.app_name, icon, summary, category, plans, tips,
    links: [
      ['软件介绍', external(app.url), BookOpen],
      ['视频演示', external(app.video_url), CirclePlay],
      ['软件下载', external(app.download_url), DownloadCloud]
    ].filter(([, url]) => url)
  }
}
