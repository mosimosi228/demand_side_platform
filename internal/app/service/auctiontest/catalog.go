package auctiontest

var iabBannerSizes = [][2]int64{
	{300, 250},
	{336, 280},
	{728, 90},
	{970, 90},
	{970, 250},
	{160, 600},
	{120, 600},
	{300, 600},
	{320, 50},
	{320, 100},
	{300, 50},
	{300, 100},
	{468, 60},
	{250, 250},
	{300, 500},
	{900, 250},
}

var deviceTypes = []int32{1, 2, 3, 4, 5, 6, 7}

var categoryCodes = []string{
	"IAB2", "IAB3", "IAB7", "IAB8", "IAB9", "IAB12", "IAB13", "IAB14",
	"IAB15", "IAB16", "IAB17", "IAB18", "IAB19", "IAB24", "IAB25-3",
}

var bannerMIMEs = []string{"image/jpeg", "image/png", "image/gif", "image/webp"}

var videoMIMEs = []string{"video/mp4", "video/webm"}

var videoPlacements = []int32{1, 2, 3, 4, 5}

var videoLinear = []int32{1, 2}

var nativeContexts = []int32{1, 2, 3}

var nativePlcmts = []int32{1, 2, 3, 4}

// adPositionNames — OpenRTB pos 0–17, те же подписи, что в форме объявления.
var adPositionNames = []string{
	"Неизвестно",
	"В верхней части страницы",
	"Закреплена на месте",
	"Ниже первого экрана",
	"В шапке страницы",
	"В подвале страницы",
	"В боковой колонке",
	"На весь экран",
	"На часть экрана",
	"В левом верхнем углу",
	"В правом верхнем углу",
	"Рамка вокруг содержимого",
	"Два блока рядом",
	"Два блока на фоне",
	"В левом нижнем углу",
	"В правом нижнем углу",
	"Буквой Г",
	"Перевёрнутой буквой Г",
}

var sampleSites = []string{"test-site-1", "test-site-2", "news-portal"}

var sampleSpots = []string{"test-spot-1", "test-spot-2", "sidebar-1"}

var sampleDomains = []string{"publisher.example", "media.example", "news.example"}

var sampleBundles = []string{"com.example.app", "com.publisher.news", "com.media.radio"}
