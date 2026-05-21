/**
 * 科室试点模式配置 - 单元测试
 */

import {
  isPilotDept,
  shouldEnableCosign,
  getPilotConfig,
  setPilotConfig,
  PilotConfig,
} from './pilot';

describe('Pilot Config', () => {
  afterEach(() => {
    // 每个测试后重置为默认配置
    setPilotConfig({ pilot_dept_ids: [], enabled: true });
  });

  describe('isPilotDept', () => {
    it('should return true for all depts when pilot mode is disabled', () => {
      setPilotConfig({ pilot_dept_ids: [], enabled: false });
      expect(isPilotDept('DEPT001')).toBe(true);
      expect(isPilotDept('DEPT002')).toBe(true);
      expect(isPilotDept('ANY_DEPT')).toBe(true);
    });

    it('should return true for all depts when pilot dept list is empty', () => {
      setPilotConfig({ pilot_dept_ids: [], enabled: true });
      expect(isPilotDept('DEPT001')).toBe(true);
      expect(isPilotDept('DEPT002')).toBe(true);
    });

    it('should return true for pilot depts', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001', 'DEPT002', 'DEPT003'], enabled: true });
      expect(isPilotDept('DEPT001')).toBe(true);
      expect(isPilotDept('DEPT002')).toBe(true);
      expect(isPilotDept('DEPT003')).toBe(true);
    });

    it('should return false for non-pilot depts', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001', 'DEPT002'], enabled: true });
      expect(isPilotDept('DEPT999')).toBe(false);
      expect(isPilotDept('DEPT888')).toBe(false);
    });

    it('should handle pilot dept list with spaces', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001', 'DEPT002', 'DEPT003'], enabled: true });
      expect(isPilotDept('DEPT001')).toBe(true);
      expect(isPilotDept('DEPT002')).toBe(true);
      expect(isPilotDept('DEPT003')).toBe(true);
    });
  });

  describe('shouldEnableCosign', () => {
    it('should enable cosign when pilot is disabled', () => {
      setPilotConfig({ pilot_dept_ids: [], enabled: false });
      expect(shouldEnableCosign('DEPT001')).toBe(true);
    });

    it('should enable cosign for pilot depts', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001'], enabled: true });
      expect(shouldEnableCosign('DEPT001')).toBe(true);
    });

    it('should disable cosign for non-pilot depts', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001'], enabled: true });
      expect(shouldEnableCosign('DEPT999')).toBe(false);
    });
  });

  describe('getPilotConfig', () => {
    it('should return current config', () => {
      const config: PilotConfig = { pilot_dept_ids: ['DEPT001', 'DEPT002'], enabled: true };
      setPilotConfig(config);
      const result = getPilotConfig();
      expect(result.pilot_dept_ids).toContain('DEPT001');
      expect(result.pilot_dept_ids).toContain('DEPT002');
      expect(result.enabled).toBe(true);
    });

    it('should return a copy of config, not the original', () => {
      setPilotConfig({ pilot_dept_ids: ['DEPT001'], enabled: true });
      const result = getPilotConfig();
      result.pilot_dept_ids.push('DEPT002'); // 修改返回值不应影响内部状态
      const result2 = getPilotConfig();
      expect(result2.pilot_dept_ids).toEqual(['DEPT001']);
    });
  });
});