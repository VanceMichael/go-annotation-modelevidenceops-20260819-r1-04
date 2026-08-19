package policy

func EvaluateCustodyTransferPreservesChain(ctx Context) (Result, error) {
	contract := newDecisionContract(ctx, "custody_chain")
	contract.RequireTenant()
	contract.RejectWhen(!ctx.Flags["current_seal"] || !ctx.Flags["prior_holder_signed"], "custody_chain precondition failed")
	return contract.Result()
}
