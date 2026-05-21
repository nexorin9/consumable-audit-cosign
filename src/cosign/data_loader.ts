/**
 * 数据加载器模块
 * 负责从 Go 归因引擎输出读取 JSON 数据并关联会签单
 */

export interface AttributionRecord {
  dept_id: string;
  period: string;
  item_code: string;
  item_name?: string;
  his_qty: number;
  hrp_qty: number;
  dept_qty: number;
  his_hrp_diff: number;
  his_dept_diff: number;
  hrp_dept_diff: number;
  diff_category: string;
  category_reason?: string;
  category_confidence?: number;
  audit_status: string;
  dept_explanation?: string;
}

export interface CosignRecord {
  audit_id: string;
  dept_id: string;
  dept_name?: string;
  period: string;
  total_items?: number;
  total_diff?: number;
  current_state: string;
  created_at: number;
  updated_at: number;
  version: number;
  history?: CosignHistoryEntry[];
  dept_explanation?: string;
  rejection_reason?: string;
}

export interface CosignHistoryEntry {
  from_state: string;
  to_state: string;
  actor: string;
  timestamp: number;
  comment?: string;
}

export interface DataLoadResult {
  records: AttributionRecord[];
  cosignMap: Record<string, CosignRecord>;
  lastUpdated: number;
  source: 'file' | 'api';
}

// 生成审计单 ID（基于组合键，保证同一记录每次生成相同 ID）
export function generateAuditId(
  deptId: string,
  period: string,
  itemCode: string,
  itemName?: string,
  hisQty?: number,
  hrpQty?: number,
  deptQty?: number
): string {
  const key = `${deptId}|${period}|${itemCode}`;
  // 简单的 hash 函数确保确定性
  let hash = 0;
  for (let i = 0; i < key.length; i++) {
    const char = key.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash;
  }
  return `AUDIT-${Math.abs(hash).toString(36).toUpperCase()}`;
}

// 加载归因结果 JSON（从 Go 输出目录）
export async function loadAttributionData(
  baseUrl: string = ''
): Promise<AttributionRecord[]> {
  const url = baseUrl
    ? `${baseUrl}/output/attribution_result.json`
    : '/output/attribution_result.json';

  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`无法加载归因数据: ${response.status} ${response.statusText}`);
  }

  const data: unknown = await response.json();
  const records: AttributionRecord[] = (data as AttributionRecord[])
    || (data as { records: AttributionRecord[] }).records
    || (data as { results: AttributionRecord[] }).results
    || (data as AttributionRecord[]);
  return records;
}

// 加载会签数据（从 API）
export async function loadCosignData(
  baseUrl: string = ''
): Promise<Record<string, CosignRecord>> {
  const url = baseUrl ? `${baseUrl}/cosign` : '/cosign';

  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`无法加载会签数据: ${response.status} ${response.statusText}`);
  }

  const data: unknown = await response.json();
  const cosignMap: Record<string, CosignRecord> = {};
  const records = (data as { records: CosignRecord[] }).records || [];
  records.forEach((r: CosignRecord) => {
    cosignMap[r.audit_id] = r;
  });
  return cosignMap;
}

// 合并归因数据与会签数据，返回带 audit_id 的完整记录
export function mergeWithCosign(
  attributionRecords: AttributionRecord[],
  cosignMap: Record<string, CosignRecord>
): (AttributionRecord & { audit_id: string; cosignRecord?: CosignRecord })[] {
  return attributionRecords.map((record) => {
    const auditId = generateAuditId(
      record.dept_id,
      record.period,
      record.item_code,
      record.item_name,
      record.his_qty,
      record.hrp_qty,
      record.dept_qty
    );
    return {
      ...record,
      audit_id: auditId,
      cosignRecord: cosignMap[auditId],
    };
  });
}

// 完整数据加载（归因 + 会签 + 合并）
export async function loadAllData(
  baseUrl: string = ''
): Promise<DataLoadResult> {
  const [attributionRecords, cosignMap] = await Promise.all([
    loadAttributionData(baseUrl),
    loadCosignData(baseUrl),
  ]);

  return {
    records: attributionRecords,
    cosignMap,
    lastUpdated: Date.now(),
    source: 'file',
  };
}

// 带超时的数据加载（用于轮询）
export async function loadAllDataWithTimeout(
  baseUrl: string = '',
  timeoutMs: number = 5000
): Promise<DataLoadResult> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), timeoutMs);

  try {
    const [attributionRecords, cosignMap] = await Promise.all([
      loadAttributionData(baseUrl).catch((e) => {
        clearTimeout(timeout);
        throw e;
      }),
      loadCosignData(baseUrl).catch((e) => {
        clearTimeout(timeout);
        throw e;
      }),
    ]);

    clearTimeout(timeout);
    return {
      records: attributionRecords,
      cosignMap,
      lastUpdated: Date.now(),
      source: 'file',
    };
  } catch (e) {
    clearTimeout(timeout);
    throw e;
  }
}
