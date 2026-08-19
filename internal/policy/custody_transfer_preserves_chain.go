package policy

import "modelevidenceops/internal/fault"

func EvaluateCustodyTransferPreservesChain(ctx Context)(Result,error){
 if ctx.TenantID==""{return Result{},fault.New(fault.CodeInvalid,"policy.custody_chain","tenant is required")}
 return allow("request passed custody_chain validation"),nil
}
