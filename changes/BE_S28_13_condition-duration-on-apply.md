### BE_S28_13_condition-duration-on-apply A condition holds its duration from the moment it is applied
- Added: the `conditions` apply event takes `duration` and `count`, and `conditions` and `rest` carry and answer `held`; `rest` clears by the held durations, with its `conditions` list as an override. Both the Python reference and the Go core.
