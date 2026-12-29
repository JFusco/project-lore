package repair

const codexEdit = `{"type":"thread.started","thread_id":"a"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"tool_call","id":"t","tool":"exec"}}
{"type":"item.started","item":{"type":"file_change","id":"x","status":"in_progress","changes":[{"kind":"update","path":"state"}]}}
{"type":"item.completed","item":{"type":"file_change","id":"x","status":"completed","changes":[{"kind":"update","path":"state"}]}}
{"type":"item.completed","item":{"type":"tool_call","id":"t","tool":"exec"}}
{"type":"turn.completed"}`

const claudeEdit = `{"type":"system","subtype":"init","session_id":"a"}
{"type":"assistant","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"x","name":"Edit","input":{"file_path":"/work/state"}}]}}
{"type":"user","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"x","is_error":false}]}}
{"type":"result","session_id":"a","subtype":"success","is_error":false}`
