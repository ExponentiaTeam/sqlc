  2. STRUCT types → interface{} 🔴
  Metadata   interface{} `json:"metadata"`    // Should be proper struct
  Attributes interface{} `json:"attributes"`  // Should be []struct
    - No type information at all!
    - Need to define custom types and parse manually
    - Defeats the purpose of code generation

  ⚠️ Suboptimal Mappings

  3. NUMERIC/BIGNUMERIC → string 🟡
  Revenue    string         // NUMERIC becomes string!
  TotalValue sql.NullString // BIGNUMERIC becomes string!
    - Loses numeric type safety
    - Must use math/big.Rat for precise decimal math
    - Can't do arithmetic without parsing
  4. JSON → sql.NullString 🟡
  Properties sql.NullString // Should be json.RawMessage
    - Requires manual JSON parsing
    - Less efficient than json.RawMessage
  5. TIME → sql.NullString 🟡
  TransactionTime sql.NullString // TIME stored as string
    - No native Go "time of day" type
    - Need to parse "15:04:05" format manually
  6. GEOGRAPHY → sql.NullString 🟡
  Location sql.NullString // WKT/WKB as string
    - Actually reasonable (no native Go spatial type)
    - Need spatial library for geometry operations
