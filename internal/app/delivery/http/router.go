package http

import (
	"ad-network/demand/internal/app/delivery/http/handler"
	"ad-network/demand/internal/app/delivery/http/mws"
	finance "ad-network/demand/modules/finance/adapter"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"
	"github.com/go-chi/render"
	"log/slog"
	"net/http"
)

// NewRouter собирает HTTP-маршруты.
func NewRouter(log *slog.Logger, pages []string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.CleanPath)
	r.Use(httplog.RequestLogger(log, &httplog.Options{
		Level:         slog.LevelInfo,
		Schema:        httplog.SchemaOTEL,
		RecoverPanics: false,
	}))
	r.Use(mws.CORS(pages))
	r.NotFound(handler.Error.NotFound)
	r.MethodNotAllowed(handler.Error.NotFound)
	r.Options("/*", func(w http.ResponseWriter, r *http.Request) { render.Status(r, http.StatusOK) })
	r.Head("/*", func(w http.ResponseWriter, r *http.Request) { render.Status(r, http.StatusOK) })
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	//ui := docs.UI()
	//r.Get("/docs/openapi.yaml", handler.DocsSpec)
	//r.Handle("/docs", ui)
	//r.Handle("/docs/*", ui)
	r.Post("/auctions/{id}/bid", handler.RunAuction)
	r.Post("/{format:url|video|native|display}/ask/{id}", handler.AskAuction)
	r.Get("/bid/win", handler.BidWin)
	r.Get("/bid/loss", handler.BidLoss)
	r.Get("/bid/show", handler.BidShow)
	r.Get("/bid/click", handler.BidClick)
	r.Get("/bid/track/click", handler.BidTrackClick)
	r.Get("/bid/direct", handler.BidDirect)
	r.Get("/internal/bid/win", handler.InternalBidWin)
	r.Get("/internal/bid/loss", handler.InternalBidLoss)
	r.Get("/internal/bid/show", handler.InternalBidShow)
	r.Get("/internal/bid/click", handler.InternalBidClick)
	r.Get("/internal/bid/direct", handler.InternalBidDirect)
	r.Get("/internal/stat/snapshot", handler.StatSnapshot)

	r.Mount("/api", apiV1())
	r.Handle("/media/*", http.StripPrefix("/media/", http.FileServer(http.Dir("data/uploads"))))

	return r
}

func apiV1() http.Handler {
	r := chi.NewRouter()
	r.Use(render.SetContentType(render.ContentTypeJSON))
	r.Route("/v1", func(r chi.Router) {
		r.Post("/auth/register", handler.Register)
		r.Post("/auth/login", handler.Login)
		r.Post("/auth/refresh", handler.Refresh)
		r.Post("/auth/logout", handler.Logout)
		r.Get("/auth/providers", handler.AuthProviders)
		r.Get("/auth/google", handler.GoogleStart)
		r.Post("/auth/google", handler.GoogleToken)
		r.Post("/email/confirm", handler.ConfirmEmail)

		r.With(mws.RequireAuth).Group(func(r chi.Router) {
			r.Get("/auth/me", handler.Me)
			r.Get("/auth/account", handler.GetAccount)
			r.Post("/auth/account", handler.UpdateAccount)
			r.Post("/auth/password", handler.ChangePassword)
			r.Post("/auth/password/first", handler.SetFirstPassword)
			r.Get("/auth/credentials", handler.CredentialState)
			r.Post("/auth/totp/start", handler.StartTOTP)
			r.Post("/auth/totp/confirm", handler.ConfirmTOTP)
			r.Post("/auth/totp/disable", handler.DisableTOTP)
			r.Post("/auth/email/send", handler.SendEmail)
			r.Get("/users", handler.ListUsers)
			r.Post("/uploads", handler.UploadMedia)
			r.Get("/media-config", handler.MediaConfig)
			r.Get("/remote-image", handler.RemoteImage)
			r.With(mws.Paginate).Get("/auctions", handler.ListAuctions)

			r.Get("/auctions/{id}", handler.GetAuction)
			r.With(mws.RequirePermission("auction.create")).Post("/auctions", handler.CreateAuction)
			r.With(mws.RequirePermission("auction.update")).Put("/auctions/{id}", handler.UpdateAuction)
			r.With(mws.RequirePermission("auction.delete")).Delete("/auctions/{id}", handler.DeleteAuction)
			r.With(mws.RequirePermission("auction.test")).Post("/auctions/{id}/test", handler.RunAuctionTest)
			r.With(mws.RequirePermission("auction.update"), mws.Paginate).Get("/auctions/{id}/users", handler.ListAuctionUsers)
			r.With(mws.RequirePermission("auction.update")).Post("/auctions/{id}/users", handler.AddAuctionUser)
			r.With(mws.RequirePermission("auction.update")).Delete("/auctions/{id}/users/{user_id}", handler.RemoveAuctionUser)

			r.Post("/campaigns", handler.CreateCampaign)
			r.With(mws.Paginate).Get("/campaigns", handler.ListCampaigns)
			r.Get("/campaigns/{id}", handler.GetCampaign)
			r.Get("/campaigns/{id}/buy", handler.CheckCampaignBuy)
			r.Get("/campaigns/{id}/budget", handler.GetCampaignBudget)
			r.Get("/campaigns/{id}/schedule", handler.GetCampaignSchedule)
			r.Put("/campaigns/{id}/schedule", handler.PutCampaignSchedule)
			r.Get("/campaigns/{id}/prices", handler.GetCampaignPrices)
			r.Put("/campaigns/{id}/prices", handler.PutCampaignPrices)
			r.Get("/profile", handler.GetProfile)
			r.Put("/profile", handler.PutProfile)
			r.Get("/stats", handler.GetStats)
			r.Put("/campaigns/{id}", handler.UpdateCampaign)
			r.Delete("/campaigns/{id}", handler.DeleteCampaign)

			r.Post("/campaign-auctions", handler.CreateCampaignAuction)
			r.Get("/campaign-auctions", handler.ListCampaignAuctions)
			r.Delete("/campaign-auctions/{auction_id}/{campaign_id}", handler.DeleteCampaignAuction)

			r.Post("/campaign-limits", handler.CreateCampaignLimit)
			r.Get("/campaign-limits", handler.ListCampaignLimits)
			r.Put("/campaign-limits/{id}", handler.UpdateCampaignLimit)
			r.Delete("/campaign-limits/{id}", handler.DeleteCampaignLimit)

			r.Get("/sources", handler.ListSources)
			r.With(mws.RequirePermission("source.create")).Post("/sources", handler.CreateSource)
			r.With(mws.RequirePermission("source.update")).Put("/sources/{id}", handler.UpdateSource)
			r.With(mws.RequirePermission("source.delete")).Delete("/sources/{id}", handler.DeleteSource)
			r.Get("/target-lists", handler.ListTargetLists)
			r.With(mws.RequirePermission("target_dictionary.access"), mws.Paginate).Get("/target-dictionaries", handler.ListTargetDictionaries)
			r.With(mws.RequirePermission("target_dictionary.access")).Put("/target-dictionaries/{dimension}/{id}", handler.UpdateTargetDictionaryName)
			r.With(mws.RequirePermission("target_dictionary.access")).Delete("/target-dictionaries/{dimension}/{id}", handler.DeleteTargetDictionary)

			r.Post("/campaign-lists", handler.CreateCampaignList)
			r.Get("/campaign-lists", handler.ListCampaignLists)
			r.Delete("/campaign-lists", handler.DeleteCampaignList)

			r.Post("/campaign-targets", handler.CreateCampaignTarget)
			r.Get("/campaign-targets", handler.ListCampaignTargets)
			r.Delete("/campaign-targets", handler.DeleteCampaignTarget)

			r.Post("/creatives", handler.CreateCreative)
			r.With(mws.Paginate).Get("/creatives", handler.ListCreatives)
			r.Get("/creatives/{id}", handler.GetCreative)
			r.Put("/creatives/{id}", handler.UpdateCreative)
			r.Delete("/creatives/{id}", handler.DeleteCreative)

			r.Post("/url-creative-settings", handler.CreateURLSettings)
			r.Get("/url-creative-settings/{creative_id}", handler.GetURLSettings)
			r.Put("/url-creative-settings/{creative_id}", handler.UpdateURLSettings)
			r.Delete("/url-creative-settings/{creative_id}", handler.DeleteURLSettings)

			r.Post("/video-creative-settings", handler.CreateVideoSettings)
			r.Get("/video-creative-settings/{creative_id}", handler.GetVideoSettings)
			r.Put("/video-creative-settings/{creative_id}", handler.UpdateVideoSettings)
			r.Delete("/video-creative-settings/{creative_id}", handler.DeleteVideoSettings)
			r.Post("/video-vast-inspect", handler.InspectVideoVast)

			r.Post("/display-creative-settings", handler.CreateDisplaySettings)
			r.Get("/display-creative-settings/{creative_id}", handler.GetDisplaySettings)
			r.Put("/display-creative-settings/{creative_id}", handler.UpdateDisplaySettings)
			r.Delete("/display-creative-settings/{creative_id}", handler.DeleteDisplaySettings)

			r.Post("/native-creative-settings", handler.CreateNativeSettings)
			r.Get("/native-creative-settings/{creative_id}", handler.GetNativeSettings)
			r.Put("/native-creative-settings/{creative_id}", handler.UpdateNativeSettings)
			r.Delete("/native-creative-settings/{creative_id}", handler.DeleteNativeSettings)

			r.Post("/native-eventtrackers", handler.CreateNativeEventtracker)
			r.Get("/native-eventtrackers", handler.ListNativeEventtrackers)
			r.Delete("/native-eventtrackers/{id}", handler.DeleteNativeEventtracker)

			r.Post("/native-asset-types", handler.CreateNativeAssetType)
			r.Get("/native-asset-types", handler.ListNativeAssetTypes)
			r.Put("/native-asset-types/{id}", handler.UpdateNativeAssetType)
			r.Delete("/native-asset-types/{id}", handler.DeleteNativeAssetType)

			finance.Mount(r)

			r.Post("/native-assets", handler.CreateNativeAsset)
			r.Get("/native-assets", handler.ListNativeAssets)
			r.Put("/native-assets/{id}", handler.UpdateNativeAsset)
			r.Delete("/native-assets/{id}", handler.DeleteNativeAsset)
		})
	})

	return r
}
