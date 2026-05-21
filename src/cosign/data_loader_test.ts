/**
 * 数据加载集成测试
 * 验证 Go 归因结果与 Web 前端的数据通道
 */

import {
  generateAuditId,
  AttributionRecord,
  CosignRecord,
  mergeWithCosign,
} from './data_loader';

describe('data_loader', () => {
  describe('generateAuditId', () => {
    it('应生成确定性的 audit_id', () => {
      const id1 = generateAuditId('D001', '2026-04', 'I014');
      const id2 = generateAuditId('D001', '2026-04', 'I014');
      expect(id1).toBe(id2);
    });

    it('不同参数应生成不同的 audit_id', () => {
      const id1 = generateAuditId('D001', '2026-04', 'I014');
      const id2 = generateAuditId('D002', '2026-04', 'I014');
      expect(id1).not.toBe(id2);
    });

    it('应生成正确格式的 audit_id', () => {
      const id = generateAuditId('D001', '2026-04', 'I014');
      expect(id).toMatch(/^AUDIT-[A-Z0-9]+$/);
    });

    it('支持传入更多字段以提高唯一性', () => {
      const id1 = generateAuditId('D001', '2026-04', 'I014', '物资名称', 55, 50, 48);
      const id2 = generateAuditId('D001', '2026-04', 'I014', '物资名称', 55, 50, 48);
      expect(id1).toBe(id2);
    });
  });

  describe('mergeWithCosign', () => {
    it('应为归因记录生成 audit_id 并关联会签', () => {
      const attributionRecords: AttributionRecord[] = [
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I014',
          item_name: '测试物资',
          his_qty: 55,
          hrp_qty: 50,
          dept_qty: 48,
          his_hrp_diff: 5,
          his_dept_diff: 7,
          hrp_dept_diff: 2,
          diff_category: '领用未消耗',
          category_reason: '测试',
          audit_status: 'PENDING',
        },
      ];

      const cosignMap: Record<string, CosignRecord> = {
        'AUDIT-TESTID': {
          audit_id: 'AUDIT-TESTID',
          dept_id: 'D001',
          period: '2026-04',
          total_items: 1,
          total_diff: 100,
          current_state: 'PENDING',
          created_at: Date.now(),
          updated_at: Date.now(),
          version: 1,
        },
      };

      const merged = mergeWithCosign(attributionRecords, cosignMap);

      expect(merged).toHaveLength(1);
      expect(merged[0].audit_id).toBeDefined();
      expect(typeof merged[0].audit_id).toBe('string');
      expect(merged[0].audit_id.startsWith('AUDIT-')).toBe(true);
    });

    it('应正确处理无会签记录的情况', () => {
      const attributionRecords: AttributionRecord[] = [
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I007',
          his_qty: 180,
          hrp_qty: 170,
          dept_qty: 160,
          his_hrp_diff: 10,
          his_dept_diff: 20,
          hrp_dept_diff: 10,
          diff_category: '领用未消耗',
          audit_status: 'PENDING',
        },
      ];

      const cosignMap: Record<string, CosignRecord> = {};

      const merged = mergeWithCosign(attributionRecords, cosignMap);

      expect(merged).toHaveLength(1);
      expect(merged[0].audit_id).toBeDefined();
      expect(merged[0].cosignRecord).toBeUndefined();
    });

    it('应保留原始归因数据的所有字段', () => {
      const attributionRecords: AttributionRecord[] = [
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I014',
          item_name: '测试物资',
          his_qty: 55,
          hrp_qty: 50,
          dept_qty: 48,
          his_hrp_diff: 5,
          his_dept_diff: 7,
          hrp_dept_diff: 2,
          diff_category: '领用未消耗',
          category_reason: '测试',
          category_confidence: 1,
          audit_status: 'PENDING',
          dept_explanation: '说明',
        },
      ];

      const merged = mergeWithCosign(attributionRecords, {});

      expect(merged[0].dept_id).toBe('D001');
      expect(merged[0].period).toBe('2026-04');
      expect(merged[0].item_code).toBe('I014');
      expect(merged[0].item_name).toBe('测试物资');
      expect(merged[0].his_qty).toBe(55);
      expect(merged[0].hrp_qty).toBe(50);
      expect(merged[0].dept_qty).toBe(48);
      expect(merged[0].diff_category).toBe('领用未消耗');
      expect(merged[0].category_confidence).toBe(1);
      expect(merged[0].audit_status).toBe('PENDING');
      expect(merged[0].dept_explanation).toBe('说明');
    });
  });

  describe('integration - 数据流完整性', () => {
    it('从 Go 输出的 JSON 数据应能正确加载并生成 audit_id', () => {
      // 模拟 Go 输出的数据格式
      const goOutput: AttributionRecord[] = [
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I014',
          item_name: '',
          his_qty: 55,
          hrp_qty: 50,
          dept_qty: 48,
          his_hrp_diff: 5,
          his_dept_diff: 7,
          hrp_dept_diff: 2,
          diff_category: '领用未消耗',
          category_reason: 'HIS计费量大于HRP出库量，且HIS大于二级库实耗，领用未消耗',
          category_confidence: 1,
          audit_status: 'PENDING',
        },
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I007',
          item_name: '',
          his_qty: 180,
          hrp_qty: 170,
          dept_qty: 160,
          his_hrp_diff: 10,
          his_dept_diff: 20,
          hrp_dept_diff: 10,
          diff_category: '领用未消耗',
          category_reason: 'HIS计费量大于HRP出库量，且HIS大于二级库实耗，领用未消耗',
          category_confidence: 1,
          audit_status: 'PENDING',
        },
      ];

      const merged = mergeWithCosign(goOutput, {});

      expect(merged).toHaveLength(2);
      expect(merged[0].audit_id).toBeDefined();
      expect(merged[1].audit_id).toBeDefined();
      // 不同 item_code 应生成不同的 audit_id
      expect(merged[0].audit_id).not.toBe(merged[1].audit_id);
    });

    it('应正确关联已存在的会签记录', () => {
      const goOutput: AttributionRecord[] = [
        {
          dept_id: 'D001',
          period: '2026-04',
          item_code: 'I014',
          his_qty: 55,
          hrp_qty: 50,
          dept_qty: 48,
          his_hrp_diff: 5,
          his_dept_diff: 7,
          hrp_dept_diff: 2,
          diff_category: '领用未消耗',
          audit_status: 'PENDING',
        },
      ];

      // 生成与上面记录相同的 audit_id
      const auditId = generateAuditId('D001', '2026-04', 'I014');
      const cosignMap: Record<string, CosignRecord> = {
        [auditId]: {
          audit_id: auditId,
          dept_id: 'D001',
          period: '2026-04',
          current_state: 'DEPT_CONFIRMED',
          created_at: Date.now(),
          updated_at: Date.now(),
          version: 1,
        },
      };

      const merged = mergeWithCosign(goOutput, cosignMap);

      expect(merged[0].audit_id).toBe(auditId);
      expect(merged[0].cosignRecord).toBeDefined();
      expect(merged[0].cosignRecord?.current_state).toBe('DEPT_CONFIRMED');
    });
  });
});
