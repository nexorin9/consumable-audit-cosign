/**
 * 科室试点模式配置
 * 支持仅对特定科室开启会签流程
 */

export interface PilotConfig {
  // 试点科室 ID 列表
  pilot_dept_ids: string[];
  // 是否启用试点模式（false = 全量科室都会签）
  enabled: boolean;
}

// 默认配置：空列表 + 启用 = 所有科室均可会签
const DEFAULT_CONFIG: PilotConfig = {
  pilot_dept_ids: [],
  enabled: true,
};

// 当前配置（可通过环境变量或配置文件覆盖）
let currentConfig: PilotConfig = { ...DEFAULT_CONFIG };

/**
 * 从环境变量加载配置
 * 所有配置项都有显式默认值，便于测试环境重置
 */
export function loadConfigFromEnv(): void {
  const envConfig = process.env.PILOT_DEPT_IDS;
  const envEnabled = process.env.PILOT_MODE_ENABLED;

  // 重置为默认状态
  currentConfig.pilot_dept_ids = [];
  currentConfig.enabled = true;

  // 如果环境变量设置了试点科室列表，则启用试点模式
  if (envConfig !== undefined && envConfig.trim().length > 0) {
    const depts = envConfig.split(',').map(s => s.trim()).filter(s => s.length > 0);
    currentConfig.pilot_dept_ids = depts;
    // 当有明确试点列表时，enabled 保持 true
  }

  // 如果环境变量明确设置了 enabled 状态
  if (envEnabled !== undefined) {
    currentConfig.enabled = envEnabled.toLowerCase() === 'true';
  }
}

/**
 * 手动设置配置（用于测试或运行时动态调整）
 */
export function setPilotConfig(config: PilotConfig): void {
  currentConfig = { ...config };
}

/**
 * 获取当前配置（返回副本，防止外部修改影响内部状态）
 */
export function getPilotConfig(): PilotConfig {
  return {
    pilot_dept_ids: [...currentConfig.pilot_dept_ids],
    enabled: currentConfig.enabled,
  };
}

/**
 * 检查某科室是否在试点范围内
 * @param deptId 科室编码
 * @returns true = 该科室启用了会签流程，false = 仅展示审计报告不开启会签
 */
export function isPilotDept(deptId: string): boolean {
  // 如果试点模式未启用，所有科室都启用会签
  if (!currentConfig.enabled) {
    return true;
  }

  // 如果试点科室列表为空，所有科室都启用会签
  if (currentConfig.pilot_dept_ids.length === 0) {
    return true;
  }

  // 检查是否在试点列表中
  return currentConfig.pilot_dept_ids.includes(deptId);
}

/**
 * 检查是否应该对某科室开启会签流程
 * @param deptId 科室编码
 * @returns true = 开启完整会签流程，false = 仅展示审计报告
 */
export function shouldEnableCosign(deptId: string): boolean {
  return isPilotDept(deptId);
}

/**
 * 获取非试点科室列表（用于 UI 判断）
 */
export function getNonPilotDepts(): string[] {
  if (!currentConfig.enabled || currentConfig.pilot_dept_ids.length === 0) {
    return [];
  }
  return currentConfig.pilot_dept_ids;
}