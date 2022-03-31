syntax = "proto3";

package {{.Package}};
import "google/api/annotations.proto";
option go_package = "{{.GoPackage}}";

service {{.Service}} {
	rpc Create{{.Service}} (Create{{.Service}}Request) returns (Create{{.Service}}Reply){
		 option (google.api.http) = {
		 	post: "/api/v1/{{.ServiceLower}}",
			body: "*"
		};
	};
	rpc Update{{.Service}} (Update{{.Service}}Request) returns (Update{{.Service}}Reply){
		option (google.api.http) = {
		 	put: "/api/v1/{{.ServiceLower}}/{target_id}",
			body: "*"
		};
	};
	rpc Delete{{.Service}} (Delete{{.Service}}Request) returns (Delete{{.Service}}Reply){
		option (google.api.http) = {
		 	delete: "/api/v1/{{.ServiceLower}}/{target_id}"
		};
	};
	rpc Get{{.Service}} (Get{{.Service}}Request) returns (Get{{.Service}}Reply){
		option (google.api.http) = {
		 	get: "/api/v1/{{.ServiceLower}}/{target_id}"
		};
	};
	rpc List{{.Service}} (List{{.Service}}Request) returns (List{{.Service}}Reply){
		option (google.api.http) = {
		 	get: "/api/v1/{{.ServiceLower}}"
		};
	};
}

message Create{{.Service}}Request {}
message Create{{.Service}}Reply {}

message Update{{.Service}}Request {
	string target_id = 1;
}
message Update{{.Service}}Reply {}

message Delete{{.Service}}Request {
	string target_id = 1;
}
message Delete{{.Service}}Reply {}

message Get{{.Service}}Request {
	string target_id = 1;
}
message Get{{.Service}}Reply {}

message List{{.Service}}Request {}
message List{{.Service}}Reply {}