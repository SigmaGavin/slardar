syntax = "proto3";

package api.hello;

import "google/api/annotations.proto";

option go_package = "{{ .name }}/api/hello;hello";

service Hello {
	rpc CreateHello (CreateHelloRequest) returns (CreateHelloReply){
		 option (google.api.http) = {
		 	post: "/api/v1/hello",
			body: "*"
		};
	};
	rpc UpdateHello (UpdateHelloRequest) returns (UpdateHelloReply){
		option (google.api.http) = {
		 	put: "/api/v1/hello/{target_id}",
			body: "*"
		};
	};
	rpc DeleteHello (DeleteHelloRequest) returns (DeleteHelloReply){
		option (google.api.http) = {
		 	delete: "/api/v1/hello/{target_id}"
		};
	};
	rpc GetHello (GetHelloRequest) returns (GetHelloReply){
		option (google.api.http) = {
		 	get: "/api/v1/hello/{target_id}"
		};
	};
	rpc ListHello (ListHelloRequest) returns (ListHelloReply){
		option (google.api.http) = {
		 	get: "/api/v1/hello"
		};
	};
}

message CreateHelloRequest {
}
message CreateHelloReply {}

message UpdateHelloRequest {
	string target_id = 1;
}
message UpdateHelloReply {
}

message DeleteHelloRequest {
	string target_id = 1;
}
message DeleteHelloReply {}

message GetHelloRequest {
	string target_id = 1;
}
message GetHelloReply {}

message ListHelloRequest {}
message ListHelloReply {}