// What a failed API call means to the UI. Every transport and decoding failure maps to one of these; the message
// never carries the request headers or the token.
enum ApiErrorKind {
  /// 401/403: the token is missing, wrong or revoked. The UI shows "not connected".
  unauthorized,
  notFound,

  /// Any other 4xx.
  rejected,
  server,

  /// Connection refused, reset, DNS or timeout.
  offline,

  /// A 200 whose body is not the JSON object the contract promises.
  badBody,

  /// The reply names a schema newer than this client knows: the UI shows "update the app".
  schemaTooNew,
}

class ApiError implements Exception {
  const ApiError(this.kind, this.message, {this.status = 0});
  final ApiErrorKind kind;
  final String message;
  final int status;

  @override
  String toString() => 'ApiError(${kind.name}): $message';
}

ApiError errorForStatus(String path, int status) {
  final kind = switch (status) {
    401 || 403 => ApiErrorKind.unauthorized,
    404 => ApiErrorKind.notFound,
    >= 500 => ApiErrorKind.server,
    _ => ApiErrorKind.rejected,
  };
  return ApiError(kind, 'GET $path: HTTP $status', status: status);
}
