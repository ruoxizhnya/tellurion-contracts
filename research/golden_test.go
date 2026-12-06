package research

import "testing"

// 黄金向量：canonical 字节与 content_hash 一旦钉住，任何字段重排、空白变化、
// 排序规则变化、数字归一或域标签变化都会让这里红。向量由首次实现产出后逐字
// 冻结；后续版本必须新域标签 + 新向量，不得就地改。
func TestGoldenVectors(t *testing.T) {
	t.Run("ResearchSpec", func(t *testing.T) {
		s := validResearchSpec(t)
		const wantCanonical = `{"research_id":"e-v44-2-momentum","version":"v1","owner":"research-desk","investment_question":"Does 10-day momentum survive next-open execution costs?","economic_hypothesis":"Short-horizon trend persistence under slow information diffusion.","counter_hypotheses":["mean_reversion_works","regime_shift_explains_returns"],"asset_scope":["a_share"],"account_scope":"research-only paper portfolio","benchmark":"csi300","prediction_horizon_days":10,"holding_horizon_days":10,"capacity_budget":50000000,"risk_budget":0.02,"forbidden_scope":["live_trading","xtp"],"data_rights":"research license, no redistribution","decision_rights":"research committee","approval_policy":"two-person review before any promotion attempt","registration_mode":"retrospective_replay","evidence_eligibility":"research_only"}`
		const wantHash = "4a420e867dea87c201a18a1080abd3fb151f735ccdd89e9470d50d0af92e1d57"
		assertGolden(t, "ResearchSpec", s.CanonicalBytes, s.Hash, s.Validate, wantCanonical, wantHash)
	})

	t.Run("UniverseSpec", func(t *testing.T) {
		u := validUniverseSpec(t)
		const wantCanonical = `{"universe_id":"e-v44-2-universe","version":"v1","membership_rule":"explicit_symbols","effective_start":"2025-01-02","effective_end":"2026-11-13","symbols":["000001.SZ","000002.SZ","600000.SH"],"listing_age_rule":"at least 120 trading days before a fold starts","suspension_rule":"use last tradable close; never forward-fill a suspended bar","st_rule":"exclude ST names at the fold start","liquidity_rule":"20-day median turnover >= 10m CNY","price_rule":"exclude limit-up/limit-down fills","delisting_rule":"force exit on the last tradable day","corporate_action_rule":"adjust prices with the core corporate-action ledger","members":[{"symbol":"000001.SZ","inclusion_reason":"survivor with complete bars","source_ref":"fixture:e-v44-2#000001.SZ","listed_on":"1991-04-03","delisted_on":null},{"symbol":"000002.SZ","inclusion_reason":"delisted inside the replay window","source_ref":"fixture:e-v44-2#000002.SZ","listed_on":"1991-01-29","delisted_on":"2002-06-14"},{"symbol":"600000.SH","inclusion_reason":"survivor with complete bars","source_ref":"fixture:e-v44-2#600000.SH","listed_on":"1999-11-10","delisted_on":null}],"pit_assertion":"not_asserted","registration_mode":"retrospective_replay","evidence_eligibility":"research_only"}`
		const wantHash = "641b4995296eb53fd18fe015f9b90b83c981e0624772a11d2799febe81dcb81b"
		assertGolden(t, "UniverseSpec", u.CanonicalBytes, u.Hash, u.Validate, wantCanonical, wantHash)
	})

	t.Run("LabelSpec", func(t *testing.T) {
		l := validLabelSpec(t)
		const wantCanonical = `{"label_id":"wfa-eval-v1","version":"v1","label_type":"rule_strategy_evaluation","return_definition_ref":"ashare-metric-v1","metric_caliber_ref":"core.walkforward.metric_caliber/v1","primary_metrics":["avg_test_return","avg_test_sharpe","overall_pass"],"benchmark_ref":"csi300-v1","prediction_horizon_days":10,"holding_horizon_days":10,"signal_time":"same_close","execution_time":"next_open","label_window":"train_test_fold","suspension_policy":"mark suspended days as not tradable","delisting_policy":"force exit on the last tradable day","tradability_policy":"exclude limit-up/limit-down fills","cost_treatment":"commission_rate=0.0003, slippage_rate=0.001","overlap_policy":"no training labels in M0; fold-level evaluation only","registration_mode":"retrospective_replay","evidence_eligibility":"research_only"}`
		const wantHash = "1ff3d5c9f52dfa066cb059053effb9dea1f2f685c36bda0fc9658cf299db3922"
		assertGolden(t, "LabelSpec", l.CanonicalBytes, l.Hash, l.Validate, wantCanonical, wantHash)
	})

	t.Run("ResearchProtocol", func(t *testing.T) {
		p := validProtocol(t)
		const wantCanonical = `{"protocol_id":"replay-e-v44-2","version":"v1","research_ref":{"id":"e-v44-2-momentum","version":"v1","content_hash":"4a420e867dea87c201a18a1080abd3fb151f735ccdd89e9470d50d0af92e1d57"},"snapshot_ref":{"dataset_identity":"tellurion-data:bars:ashare","data_version":"2026-11-13","source":"tellurion-data:fixture:e-v44-2@2026-11-13"},"universe_ref":{"id":"e-v44-2-universe","version":"v1","content_hash":"641b4995296eb53fd18fe015f9b90b83c981e0624772a11d2799febe81dcb81b"},"label_ref":{"id":"wfa-eval-v1","version":"v1","content_hash":"1ff3d5c9f52dfa066cb059053effb9dea1f2f685c36bda0fc9658cf299db3922"},"baseline_ref":"legacy-e-v44-2/v1","base_run_spec":{"strategy":"momentum","strategy_params":{"lookback_days":10,"rebalance":"daily","top_n":5},"start_date":"2025-01-02","end_date":"2026-11-13","initial_capital":1000000,"commission_rate":0.0003,"slippage_rate":0.001,"fill_timing":"next_open","seed":7},"wfa_plan":{"train_days":90,"test_days":90,"step_days":90,"min_train_days":90},"purge_embargo":{"purge_days":2,"embargo_days":2},"parameter_space":{"lookback_days":10,"rebalance":"daily","top_n":5},"trial_budget":{"max_trials":12,"counting_rule":"attempts"},"primary_metric":"overall_pass","secondary_metrics":["avg_degradation","avg_test_return","avg_test_sharpe"],"risk_constraints":"max 2% daily loss; no leverage","cost_model_ref":"core.fees.ashare/v1","execution_assumptions":"next_open fills with 0.1% slippage; no partial fills","random_seeds":[7,11],"stopping_rules":["trial_budget_exhausted","daily_loss_limit_hit"],"pass_fail_inconclusive_rules":"passed only when locked+valid+nonzero OOS fills+overall_pass; missing lock/data or zero fills => inconclusive","registration_mode":"retrospective_replay","evidence_eligibility":"research_only"}`
		const wantHash = "9b45df22a10add09a6e2486ce1bd5f0ef0b8bc40f409546e9ac122e2a29b44ee"
		assertGolden(t, "ResearchProtocol", p.CanonicalBytes, p.Hash, p.Validate, wantCanonical, wantHash)
	})

	t.Run("ProtocolRef", func(t *testing.T) {
		r := validProtocolRef(t)
		const wantCanonical = `{"protocol_id":"replay-e-v44-2","version":"v1","content_hash":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"}`
		const wantHash = "01e0767ebc33a64d915f19e6fb7d0b4a52bd884a3e63f1921269a1d633e97ce1"
		assertGolden(t, "ProtocolRef", r.CanonicalBytes, r.Hash, r.Validate, wantCanonical, wantHash)
	})
}

func assertGolden(
	t *testing.T,
	name string,
	canonical func() ([]byte, error),
	hash func() (string, error),
	validate func() error,
	wantCanonical, wantHash string,
) {
	t.Helper()
	gotCanonical, err := canonical()
	if err != nil {
		t.Fatalf("%s.CanonicalBytes 失败：%v", name, err)
	}
	if string(gotCanonical) != wantCanonical {
		t.Errorf("%s canonical 漂移：\n got: %s\nwant: %s", name, gotCanonical, wantCanonical)
	}
	gotHash, err := hash()
	if err != nil {
		t.Fatalf("%s.Hash 失败：%v", name, err)
	}
	if gotHash != wantHash {
		t.Errorf("%s hash 漂移：got %s，want %s", name, gotHash, wantHash)
	}
	if err := validate(); err != nil {
		t.Errorf("%s 黄金夹具本身 Validate 失败：%v", name, err)
	}
}
