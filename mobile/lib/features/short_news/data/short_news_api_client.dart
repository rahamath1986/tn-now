import 'package:dio/dio.dart';

/// Strongly-typed API client covering every TN24 Short News backend endpoint:
/// - App config, locations (with PIN code lookup), feed, videos, jobs, feedback
/// - Social likes, dislikes, reaction summaries, bookmarks, threaded comments,
///   comment likes, comment flags, story reports, and share tracking
/// - Citizen reporter post submission (into CMS PENDING approval queue)
/// - CMS overview & report moderation endpoints
class ShortNewsApiClient {
  final Dio _dio;

  ShortNewsApiClient({String baseUrl = 'https://www.tn24.in'})
      : _dio = Dio(
          BaseOptions(
            baseUrl: baseUrl,
            connectTimeout: const Duration(seconds: 10),
            receiveTimeout: const Duration(seconds: 15),
            headers: const {'Content-Type': 'application/json'},
          ),
        );

  ShortNewsApiClient.withDio(this._dio);

  // ── App Companion Endpoints ──

  Future<Map<String, dynamic>?> fetchConfig() async {
    final res = await _dio.get<Map<String, dynamic>>('/api/app/config');
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<List<Map<String, dynamic>>> fetchLocations({String query = ''}) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/api/app/locations',
      queryParameters: query.isEmpty ? null : {'q': query},
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<List<Map<String, dynamic>>> fetchFeed({
    String lang = 'ta',
    String tab = 'news',
    String category = '',
    String district = '',
    String pincode = '',
    String query = '',
    String userId = '',
    int hours = 0,
    int limit = 30,
    int offset = 0,
  }) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/api/app/feed',
      queryParameters: {
        'lang': lang,
        'tab': tab,
        if (category.isNotEmpty) 'category': category,
        if (district.isNotEmpty) 'district': district,
        if (pincode.isNotEmpty) 'pincode': pincode,
        if (query.isNotEmpty) 'q': query,
        if (userId.isNotEmpty) 'user_id': userId,
        if (hours > 0) 'hours': hours,
        'limit': limit,
        'offset': offset,
      },
    );
    final data = res.data?['data'] as Map<String, dynamic>?;
    final items = data?['items'] as List<dynamic>? ?? const [];
    return items.cast<Map<String, dynamic>>();
  }

  Future<List<Map<String, dynamic>>> fetchVideos({
    String userId = '',
    int limit = 20,
    int offset = 0,
  }) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/api/app/videos',
      queryParameters: {
        if (userId.isNotEmpty) 'user_id': userId,
        'limit': limit,
        'offset': offset,
      },
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<List<Map<String, dynamic>>> fetchJobs({
    String district = '',
    String query = '',
  }) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/api/app/jobs',
      queryParameters: {
        if (district.isNotEmpty) 'district': district,
        if (query.isNotEmpty) 'q': query,
      },
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<bool> submitFeedback({
    required String userId,
    required int rating,
    required String topic,
    required String message,
    String language = 'ta',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/api/app/feedback',
      data: {
        'userId': userId,
        'rating': rating,
        'topic': topic,
        'message': message,
        'appVersion': '1.0.0',
        'language': language,
      },
    );
    return res.data?['success'] == true;
  }

  Future<Map<String, dynamic>?> submitReporterArticle({
    required String title,
    required String summary,
    required String category,
    required String district,
    String language = 'ta',
    String authorUserId = '',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/api/app/articles/post',
      data: {
        'title': title,
        'summary': summary,
        'category': category,
        'district': district,
        'language': language,
        if (authorUserId.isNotEmpty) 'authorUserId': authorUserId,
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  // ── Social Likes, Dislikes, Comments, Reports, Shares & Bookmarks ──

  Future<Map<String, dynamic>?> setLike({
    required String contentId,
    required String userId,
    bool remove = false,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/like',
      data: {
        'contentId': contentId,
        'userId': userId,
        'action': remove ? 'unlike' : 'like',
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<Map<String, dynamic>?> setDislike({
    required String contentId,
    required String userId,
    bool remove = false,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/dislike',
      data: {
        'contentId': contentId,
        'userId': userId,
        'action': remove ? 'undislike' : 'dislike',
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<Map<String, dynamic>?> fetchReactions({
    required String contentId,
    String userId = '',
  }) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/social/reactions',
      queryParameters: {
        'content_id': contentId,
        if (userId.isNotEmpty) 'user_id': userId,
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<bool> setBookmark({
    required String contentId,
    required String userId,
    bool remove = false,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/bookmark',
      data: {
        'contentId': contentId,
        'userId': userId,
        'action': remove ? 'unbookmark' : 'bookmark',
      },
    );
    return res.data?['success'] == true;
  }

  Future<List<Map<String, dynamic>>> fetchBookmarks(String userId) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/social/bookmarks',
      queryParameters: {'user_id': userId},
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<List<Map<String, dynamic>>> fetchComments({
    required String contentId,
    String userId = '',
    bool parentalControl = false,
  }) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/social/comments',
      queryParameters: {
        'content_id': contentId,
        if (userId.isNotEmpty) 'user_id': userId,
        if (parentalControl) 'parental': 'true',
      },
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<Map<String, dynamic>?> postComment({
    required String contentId,
    required String userId,
    required String body,
    String authorName = '',
    String location = '',
    String parentId = '',
    String replyTo = '',
    bool parentalControl = false,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/comment',
      data: {
        'contentId': contentId,
        'userId': userId,
        'authorName': authorName,
        'location': location,
        if (parentId.isNotEmpty) 'parentId': parentId,
        if (replyTo.isNotEmpty) 'replyTo': replyTo,
        'body': body,
        'parental': parentalControl,
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<Map<String, dynamic>?> toggleCommentLike({
    required String commentId,
    required String userId,
    bool remove = false,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/comment/like',
      data: {
        'commentId': commentId,
        'userId': userId,
        'action': remove ? 'unlike' : 'like',
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<bool> flagComment({
    required String commentId,
    required String reporterId,
    String reason = 'Abusive or spam',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/comment/flag',
      data: {
        'commentId': commentId,
        'reporterId': reporterId,
        'reason': reason,
      },
    );
    return res.data?['success'] == true;
  }

  Future<bool> reportContent({
    required String contentId,
    required String reporterId,
    required String reason,
    String details = '',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/report',
      data: {
        'contentId': contentId,
        'reporterId': reporterId,
        'reason': reason,
        'details': details,
      },
    );
    return res.data?['success'] == true;
  }

  Future<Map<String, dynamic>?> trackShare({
    required String contentId,
    required String channel,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/social/share',
      data: {'contentId': contentId, 'channel': channel},
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  // ── CMS Overview & Moderation Endpoints ──

  Future<Map<String, dynamic>?> fetchCmsOverview() async {
    final res = await _dio.get<Map<String, dynamic>>('/api/app/cms/overview');
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<Map<String, dynamic>?> fetchCmsReports() async {
    final res = await _dio.get<Map<String, dynamic>>('/api/app/cms/reports');
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<bool> resolveCmsReport({
    required String type, // 'story' | 'comment'
    required String id,
    String action = 'resolve', // 'resolve' | 'dismiss' | 'hide_comment'
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/api/app/cms/reports/resolve',
      data: {'type': type, 'id': id, 'action': action},
    );
    return res.data?['success'] == true;
  }

  // ── RBAC Roles (admin, reviewer, reporter) & In-Feed Mobile Ads ──

  Future<Map<String, dynamic>?> fetchCurrentCmsRole() async {
    final res = await _dio.get<Map<String, dynamic>>('/admin/api/me');
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<List<Map<String, dynamic>>> fetchCmsUsers() async {
    final res = await _dio.get<Map<String, dynamic>>('/admin/api/users');
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<Map<String, dynamic>?> createCmsUser({
    required String username,
    required String password,
    required String role, // 'admin' | 'reviewer' | 'reporter'
    String displayName = '',
    String email = '',
    String district = 'Tamil Nadu',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/admin/api/users',
      data: {
        'username': username,
        'password': password,
        'role': role,
        'displayName': displayName,
        'email': email,
        'district': district,
      },
    );
    return res.data?['data'] as Map<String, dynamic>?;
  }

  Future<bool> updateCmsUserRole({
    required String id,
    required String role,
    bool isActive = true,
    String district = 'Tamil Nadu',
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/admin/api/users/update',
      data: {
        'id': id,
        'role': role,
        'isActive': isActive,
        'district': district,
      },
    );
    return res.data?['success'] == true;
  }

  Future<List<Map<String, dynamic>>> fetchInFeedAds({String district = ''}) async {
    final res = await _dio.get<Map<String, dynamic>>(
      '/api/app/ads',
      queryParameters: district.isEmpty ? null : {'district': district},
    );
    final raw = res.data?['data'] as List<dynamic>? ?? const [];
    return raw.cast<Map<String, dynamic>>();
  }

  Future<bool> trackInFeedAd({
    required String adId,
    required String event, // 'impression' | 'click'
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/api/app/ads/track',
      data: {'adId': adId, 'event': event},
    );
    return res.data?['success'] == true;
  }
}
