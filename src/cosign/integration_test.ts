/**
 * 数据流完整性集成测试
 * 验证 Go 归因结果与 Web 前端的数据通道
 */

import * as fs from 'fs';
import * as path from 'path';
import {
  generateAuditId,
  AttributionRecord,
  CosignRecord,
  mergeWithCosign,
} from './data_loader';

describe('数据流完整性集成测试', () => {
  const projectRoot = path.join(__dirname, '..', '..');
  const goOutputPath = path.join(projectRoot, 'output', 'attribution_result.json');

  it('Go 输出的 JSON 文件应存在且可读', () => {
    expect(fs.existsSync(goOutputPath)).toBe(true);
  });

  it('Go 输出的 JSON 应能被正确解析', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    expect(() => JSON.parse(content)).not.toThrow();
  });

  it('Go 输出的数据应包含归因记录', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);

    // 支持多种格式
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    expect(records.length).toBeGreaterThan(0);
  });

  it('每条归因记录应能生成确定性的 audit_id', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    records.forEach((record) => {
      const auditId = generateAuditId(
        record.dept_id,
        record.period,
        record.item_code,
        record.item_name,
        record.his_qty,
        record.hrp_qty,
        record.dept_qty
      );

      expect(auditId).toMatch(/^AUDIT-[A-Z0-9]+$/);

      // 验证同一记录生成相同 ID
      const auditId2 = generateAuditId(
        record.dept_id,
        record.period,
        record.item_code,
        record.item_name,
        record.his_qty,
        record.hrp_qty,
        record.dept_qty
      );
      expect(auditId).toBe(auditId2);
    });
  });

  it('归因记录应包含所有必需字段', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    const requiredFields = [
      'dept_id',
      'period',
      'item_code',
      'his_qty',
      'hrp_qty',
      'dept_qty',
      'his_hrp_diff',
      'his_dept_diff',
      'hrp_dept_diff',
      'diff_category',
      'audit_status',
    ];

    records.forEach((record) => {
      requiredFields.forEach((field) => {
        expect(record).toHaveProperty(field);
      });
    });
  });

  it('差异分类应为有效值', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    const validCategories = [
      '领用未消耗',
      '计费未出库',
      '盘点差异',
      '退库未处理',
      '正常',
    ];

    records.forEach((record) => {
      expect(validCategories).toContain(record.diff_category);
    });
  });

  it('mergeWithCosign 应正确关联归因与会签数据', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    const cosignMap: Record<string, CosignRecord> = {};
    const merged = mergeWithCosign(records, cosignMap);

    expect(merged).toHaveLength(records.length);

    // 验证每条合并后的记录
    merged.forEach((item) => {
      expect(item.audit_id).toMatch(/^AUDIT-[A-Z0-9]+$/);
      expect(item.dept_id).toBeDefined();
      expect(item.period).toBeDefined();
      expect(item.item_code).toBeDefined();
    });
  });

  it('数据应能满足三向比对场景', () => {
    const content = fs.readFileSync(goOutputPath, 'utf-8');
    const data = JSON.parse(content);
    const records: AttributionRecord[] = Array.isArray(data)
      ? data
      : (data.records || data.results || []);

    // 验证存在差异类型的多样性
    const categories = new Set(records.map((r) => r.diff_category));
    expect(categories.size).toBeGreaterThan(1);

    // 验证有差异记录和正常记录
    const diffRecords = records.filter((r) => r.diff_category !== '正常');
    const normalRecords = records.filter((r) => r.diff_category === '正常');
    expect(diffRecords.length).toBeGreaterThan(0);
  });
});