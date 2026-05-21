import {
  CosignStatus,
  CosignActor,
  CosignRecord,
  transition,
  canReachTarget,
  getTimeoutHours,
  isTimedOut,
  createCosignRecord,
  applyTransition,
} from './statemachine';

describe('CosignStateMachine', () => {
  describe('transition', () => {
    it('PENDING -> DEPT_CONFIRMED by DEPT', () => {
      expect(transition('PENDING', 'DEPT_CONFIRM', 'DEPT')).toBe('DEPT_CONFIRMED');
    });

    it('DEPT_CONFIRMED -> INSURANCE_COSIGNED by INSURANCE', () => {
      expect(transition('DEPT_CONFIRMED', 'INSURANCE_COSIGN', 'INSURANCE')).toBe(
        'INSURANCE_COSIGNED'
      );
    });

    it('INSURANCE_COSIGNED -> FINANCE_REVIEWED by FINANCE', () => {
      expect(transition('INSURANCE_COSIGNED', 'FINANCE_REVIEW', 'FINANCE')).toBe(
        'FINANCE_REVIEWED'
      );
    });

    it('PENDING -> REJECTED by DEPT (reject)', () => {
      expect(transition('PENDING', 'DEPT_REJECT', 'DEPT')).toBe('REJECTED');
    });

    it('REJECTED -> APPEAL_SUBMITTED by DEPT', () => {
      expect(transition('REJECTED', 'SUBMIT_APPEAL', 'DEPT')).toBe('APPEAL_SUBMITTED');
    });

    it('invalid transition returns null', () => {
      expect(transition('PENDING', 'FINANCE_REVIEW', 'FINANCE')).toBeNull();
    });

    it('wrong actor returns null', () => {
      expect(transition('PENDING', 'DEPT_CONFIRM', 'INSURANCE')).toBeNull();
    });
  });

  describe('canReachTarget', () => {
    it('PENDING can reach DEPT_CONFIRMED', () => {
      expect(canReachTarget('PENDING', 'DEPT_CONFIRMED')).toBe(true);
    });

    it('PENDING can reach FINANCE_REVIEWED', () => {
      expect(canReachTarget('PENDING', 'FINANCE_REVIEWED')).toBe(true);
    });

    it('FINANCE_REVIEWED cannot reach DEPT_CONFIRMED', () => {
      expect(canReachTarget('FINANCE_REVIEWED', 'DEPT_CONFIRMED')).toBe(false);
    });

    it('REJECTED can reach DEPT_CONFIRMED (after appeal)', () => {
      expect(canReachTarget('REJECTED', 'DEPT_CONFIRMED')).toBe(true);
    });
  });

  describe('getTimeoutHours', () => {
    it('PENDING has 48 hour timeout', () => {
      expect(getTimeoutHours('PENDING')).toBe(48);
    });

    it('DEPT_CONFIRMED has 48 hour timeout', () => {
      expect(getTimeoutHours('DEPT_CONFIRMED')).toBe(48);
    });

    it('INSURANCE_COSIGNED has 72 hour timeout', () => {
      expect(getTimeoutHours('INSURANCE_COSIGNED')).toBe(72);
    });

    it('FINANCE_REVIEWED has no timeout', () => {
      expect(getTimeoutHours('FINANCE_REVIEWED')).toBe(0);
    });
  });

  describe('isTimedOut', () => {
    it('returns false when not timed out', () => {
      const record = createCosignRecord('audit-001');
      record.updated_at = Date.now() - 1000 * 60 * 60; // 1 hour ago
      expect(isTimedOut(record)).toBe(false);
    });

    it('returns true when timed out', () => {
      const record = createCosignRecord('audit-001');
      record.current_state = 'PENDING';
      record.updated_at = Date.now() - 1000 * 60 * 60 * 49; // 49 hours ago
      expect(isTimedOut(record)).toBe(true);
    });

    it('FINANCE_REVIEWED never times out', () => {
      const record = createCosignRecord('audit-001');
      record.current_state = 'FINANCE_REVIEWED';
      record.updated_at = Date.now() - 1000 * 60 * 60 * 1000; // very old
      expect(isTimedOut(record)).toBe(false);
    });
  });

  describe('createCosignRecord', () => {
    it('creates record with PENDING state', () => {
      const record = createCosignRecord('audit-001');
      expect(record.audit_id).toBe('audit-001');
      expect(record.current_state).toBe('PENDING');
      expect(record.version).toBe(1);
      expect(record.history).toEqual([]);
    });
  });

  describe('applyTransition', () => {
    it('applies valid transition and increments version', () => {
      const record = createCosignRecord('audit-001');
      const newRecord = applyTransition(record, 'DEPT_CONFIRM', 'DEPT');

      expect(newRecord).not.toBeNull();
      expect(newRecord!.current_state).toBe('DEPT_CONFIRMED');
      expect(newRecord!.version).toBe(2);
      expect(newRecord!.history).toHaveLength(1);
    });

    it('returns null for invalid transition', () => {
      const record = createCosignRecord('audit-001');
      const newRecord = applyTransition(record, 'FINANCE_REVIEW', 'FINANCE');
      expect(newRecord).toBeNull();
    });

    it('preserves original record history', () => {
      const record = createCosignRecord('audit-001');
      const newRecord = applyTransition(record, 'DEPT_CONFIRM', 'DEPT');
      expect(record.history).toEqual([]);
      expect(newRecord!.history).toHaveLength(1);
    });
  });
});