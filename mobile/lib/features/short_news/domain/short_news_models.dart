import 'package:flutter/material.dart';
import '../data/short_news_localized_news.dart';
import '../data/short_news_strings.dart';

enum NewsVisualTheme {
  welcome,
  policeRescue,
  riceMarket,
  monsoonRain,
  isroSpace,
  goldMarket,
  cricketStadium,
  metroRail,
  templeLamp,
  skincare,
  mobileReview,
  herbalFire,
  backPain,
  legalAlert,
  wildlife,
}

class ShortNewsArticle {
  final String id;
  final String title;
  final String titleEn;
  final String summary;
  final String summaryEn;
  final String categoryId;
  final String categoryTa;
  final String categoryEn;
  final String location;
  final String publishedAgo;
  final int publishedHoursAgo;
  final int likes;
  final int dislikes;
  final int commentCount;
  final bool isViral;
  final bool isLocal;
  final bool isUnread;
  final bool isBookmarked;
  final bool isLiked;
  final bool isDisliked;
  final bool isReported;
  final NewsVisualTheme visualTheme;
  final String tagLabel;

  const ShortNewsArticle({
    required this.id,
    required this.title,
    required this.titleEn,
    required this.summary,
    required this.summaryEn,
    required this.categoryId,
    required this.categoryTa,
    required this.categoryEn,
    required this.location,
    required this.publishedAgo,
    required this.publishedHoursAgo,
    required this.likes,
    required this.dislikes,
    required this.commentCount,
    this.isViral = false,
    this.isLocal = false,
    this.isUnread = true,
    this.isBookmarked = false,
    this.isLiked = false,
    this.isDisliked = false,
    this.isReported = false,
    required this.visualTheme,
    this.tagLabel = 'TN24',
  });

  String displayTitle(String language) {
    if (language == 'en') return titleEn;
    if (language == 'ta') return title;
    return ShortNewsLocalizedNews.articleCopy(id, language)?.title ?? titleEn;
  }

  String displaySummary(String language) {
    if (language == 'en') return summaryEn;
    if (language == 'ta') return summary;
    return ShortNewsLocalizedNews.articleCopy(id, language)?.summary ?? summaryEn;
  }

  String displayCategory(String language) =>
      ShortNewsStrings.of(language).categoryLabel(
        categoryId,
        fallback: language == 'en' ? categoryEn : categoryTa,
      );

  ShortNewsArticle copyWith({
    int? likes,
    int? dislikes,
    int? commentCount,
    bool? isUnread,
    bool? isBookmarked,
    bool? isLiked,
    bool? isDisliked,
    bool? isReported,
  }) {
    return ShortNewsArticle(
      id: id,
      title: title,
      titleEn: titleEn,
      summary: summary,
      summaryEn: summaryEn,
      categoryId: categoryId,
      categoryTa: categoryTa,
      categoryEn: categoryEn,
      location: location,
      publishedAgo: publishedAgo,
      publishedHoursAgo: publishedHoursAgo,
      likes: likes ?? this.likes,
      dislikes: dislikes ?? this.dislikes,
      commentCount: commentCount ?? this.commentCount,
      isViral: isViral,
      isLocal: isLocal,
      isUnread: isUnread ?? this.isUnread,
      isBookmarked: isBookmarked ?? this.isBookmarked,
      isLiked: isLiked ?? this.isLiked,
      isDisliked: isDisliked ?? this.isDisliked,
      isReported: isReported ?? this.isReported,
      visualTheme: visualTheme,
      tagLabel: tagLabel,
    );
  }
}

class ShortNewsComment {
  final String id;
  final int indexNumber;
  final String author;
  final String location;
  final String text;
  final String timeAgo;
  final int likes;
  final bool isLiked;
  final Color avatarColor;
  final String? replyTo;

  const ShortNewsComment({
    required this.id,
    required this.indexNumber,
    required this.author,
    required this.location,
    required this.text,
    required this.timeAgo,
    required this.likes,
    required this.avatarColor,
    this.isLiked = false,
    this.replyTo,
  });

  ShortNewsComment copyWith({
    int? likes,
    bool? isLiked,
  }) {
    return ShortNewsComment(
      id: id,
      indexNumber: indexNumber,
      author: author,
      location: location,
      text: text,
      timeAgo: timeAgo,
      likes: likes ?? this.likes,
      avatarColor: avatarColor,
      isLiked: isLiked ?? this.isLiked,
      replyTo: replyTo,
    );
  }
}

class ShortNewsVideo {
  final String id;
  final String title;
  final String titleEn;
  final String tagTa;
  final String dateLabel;
  final int durationSeconds;
  final int likes;
  final int dislikes;
  final int commentCount;
  final bool isLiked;
  final bool isDisliked;
  final NewsVisualTheme visualTheme;
  final String caption;

  const ShortNewsVideo({
    required this.id,
    required this.title,
    required this.titleEn,
    required this.tagTa,
    required this.dateLabel,
    required this.durationSeconds,
    required this.likes,
    required this.dislikes,
    required this.commentCount,
    required this.visualTheme,
    required this.caption,
    this.isLiked = false,
    this.isDisliked = false,
  });

  String displayTitle(String language) {
    if (language == 'en') return titleEn;
    if (language == 'ta') return title;
    return ShortNewsLocalizedNews.videoCopy(id, language)?.title ?? titleEn;
  }

  String displayCaption(String language) {
    if (language == 'ta') return caption;
    return ShortNewsLocalizedNews.videoCopy(id, language)?.summary ?? caption;
  }

  String get formattedDuration {
    final mins = durationSeconds ~/ 60;
    final secs = durationSeconds % 60;
    return '$mins:${secs.toString().padLeft(2, '0')}';
  }

  ShortNewsVideo copyWith({
    int? likes,
    int? dislikes,
    bool? isLiked,
    bool? isDisliked,
  }) {
    return ShortNewsVideo(
      id: id,
      title: title,
      titleEn: titleEn,
      tagTa: tagTa,
      dateLabel: dateLabel,
      durationSeconds: durationSeconds,
      likes: likes ?? this.likes,
      dislikes: dislikes ?? this.dislikes,
      commentCount: commentCount,
      visualTheme: visualTheme,
      caption: caption,
      isLiked: isLiked ?? this.isLiked,
      isDisliked: isDisliked ?? this.isDisliked,
    );
  }
}

class ShortNewsLocation {
  final String name;
  final String tamilName;
  final String typeCode; // V, C, T, D
  final String district;
  final String pincode;
  final String locality;

  const ShortNewsLocation({
    required this.name,
    required this.tamilName,
    required this.typeCode,
    required this.district,
    this.pincode = '',
    this.locality = '',
  });

  String get displayLabel => '$name ($typeCode)';
}

class ShortNewsCategory {
  final String id;
  final String labelTa;
  final String labelEn;
  final IconData icon;
  final Color color;

  const ShortNewsCategory({
    required this.id,
    required this.labelTa,
    required this.labelEn,
    required this.icon,
    required this.color,
  });

  String displayLabel(String language) => ShortNewsStrings.of(language).categoryLabel(
        id,
        fallback: language == 'en' ? labelEn : labelTa,
      );
}

class ShortNewsJobItem {
  final String id;
  final String title;
  final String organization;
  final String location;
  final String salary;
  final String deadline;
  final String badge;

  const ShortNewsJobItem({
    required this.id,
    required this.title,
    required this.organization,
    required this.location,
    required this.salary,
    required this.deadline,
    required this.badge,
  });
}

class ShortNewsInFeedAd {
  final String id;
  final String title;
  final String advertiser;
  final String imageUrl;
  final int imageWidth;
  final int imageHeight;
  final String aspectPreset;
  final int insertAfterPosition; // e.g., 2 = show after 2 post swipes
  final int repeatEvery; // 0 = once; >0 = repeat every N posts
  final String targetUrl;
  final String ctaLabel;
  final String districtFilter;
  final bool isActive;
  final int impressions;
  final int clicks;

  const ShortNewsInFeedAd({
    required this.id,
    required this.title,
    required this.advertiser,
    this.imageUrl = '',
    this.imageWidth = 1080,
    this.imageHeight = 1920,
    this.aspectPreset = 'full_post',
    this.insertAfterPosition = 2,
    this.repeatEvery = 0,
    this.targetUrl = '',
    this.ctaLabel = 'Learn More',
    this.districtFilter = '',
    this.isActive = true,
    this.impressions = 0,
    this.clicks = 0,
  });

  double get aspectRatio {
    if (imageWidth <= 0 || imageHeight <= 0) return 9 / 16;
    return (imageWidth / imageHeight).clamp(0.45, 2.2);
  }
}

/// Union item displayed in the vertical swipe feed (either a News Article or an In-Feed Ad).
class ShortNewsFeedEntry {
  final ShortNewsArticle? article;
  final ShortNewsInFeedAd? ad;

  const ShortNewsFeedEntry.article(ShortNewsArticle this.article) : ad = null;
  const ShortNewsFeedEntry.ad(ShortNewsInFeedAd this.ad) : article = null;

  bool get isAd => ad != null;
}
