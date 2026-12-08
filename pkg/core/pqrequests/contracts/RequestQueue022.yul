// Private pq-fe2a31bd-xmss-v1. Not published EIP-8205 bytecode.
// Generated per role with RECORD_BYTES, MAX_DRAIN, TARGET and OWNERSHIP_DOMAIN.
object "RequestQueue" {
  code {
    function fail() { revert(0, 0) }
    function plus(a, b) -> c {
      c := add(a, b)
      if lt(c, a) { fail() }
    }
    function times(a, b) -> c {
      c := mul(a, b)
      if and(iszero(iszero(a)), iszero(eq(div(c, a), b))) { fail() }
    }
    function fee() -> f {
      let excess := sload(0)
      if eq(excess, not(0)) { fail() }
      let accum := 17
      let output := 0
      for { let i := 1 } accum { i := plus(i, 1) } {
        output := plus(output, accum)
        accum := div(times(accum, excess), times(17, i))
      }
      f := div(output, 17)
    }
    switch eq(caller(), 0xfffffffffffffffffffffffffffffffffffffffe)
    case 1 {
      if callvalue() { fail() }
      let head := sload(2)
      let tail := sload(3)
      if lt(tail, head) { fail() }
      let count := sub(tail, head)
      if gt(count, MAX_DRAIN) { count := MAX_DRAIN }
      let output := 0
      for { let i := 0 } lt(i, count) { i := add(i, 1) } {
        let base := plus(4, times(add(head, i), div(RECORD_BYTES, 32)))
        for { let j := 0 } lt(j, div(RECORD_BYTES, 32)) { j := add(j, 1) } {
          mstore(output, sload(add(base, j)))
          sstore(add(base, j), 0)
          output := add(output, 32)
        }
      }
      head := add(head, count)
      switch eq(head, tail)
      case 1 { sstore(2, 0) sstore(3, 0) }
      default { sstore(2, head) }
      let excess := sload(0)
      if eq(excess, not(0)) { excess := 0 }
      excess := plus(excess, sload(1))
      switch gt(excess, TARGET)
      case 1 { excess := sub(excess, TARGET) }
      default { excess := 0 }
      if calldatasize() { excess := not(0) }
      sstore(0, excess)
      sstore(1, 0)
      return(0, output)
    }
    default {
      switch calldatasize()
      case 0 {
        if callvalue() { fail() }
        mstore(0, fee())
        return(0, 32)
      }
      default {
        if iszero(eq(calldatasize(), add(RECORD_BYTES, 1556))) { fail() }
        if lt(callvalue(), fee()) { fail() }
        let head := sload(2)
        let tail := sload(3)
        if or(lt(tail, head), iszero(lt(sub(tail, head), 4096))) { fail() }
        if iszero(calldataload(0)) { fail() }
        // domain || chainid (BE32) || contract address (BE32) || record.
        mstore(0, OWNERSHIP_DOMAIN)
        mstore(32, chainid())
        mstore(64, address())
        calldatacopy(96, 0, RECORD_BYTES)
        let message := keccak256(0, add(96, RECORD_BYTES))
        mstore(0, calldataload(0))
        mstore(32, message)
        calldatacopy(64, RECORD_BYTES, 1556)
        if iszero(staticcall(13300, 0x81a4, 0, 1620, 0x1000, 32)) { fail() }
        if iszero(and(eq(returndatasize(), 32), eq(mload(0x1000), 1))) { fail() }
        let base := plus(4, times(tail, div(RECORD_BYTES, 32)))
        for { let i := 0 } lt(i, div(RECORD_BYTES, 32)) { i := add(i, 1) } {
          sstore(plus(base, i), calldataload(mul(i, 32)))
        }
        sstore(3, plus(tail, 1))
        sstore(1, plus(sload(1), 1))
        calldatacopy(0, 0, RECORD_BYTES)
        log0(0, RECORD_BYTES)
        stop()
      }
    }
  }
}
