module Main exposing (main)

import Array exposing (Array)
import Browser
import Data.Catalog as Catalog
import Html exposing (Html)
import Http
import Logic
import Ports
import Ui.CopyButton
import Ui.Dropdown
import Ui.Tabs
import View.Page


main : Program Flags Model Msg
main =
    Browser.element
        { init = init
        , update = update
        , view = view
        , subscriptions = subscriptions
        }


type alias Flags =
    { theme : String
    , provider : String
    , search : String
    , vision : Bool
    , audio : Bool
    , view : String
    }


type alias Model =
    { catalog : Catalog.Remote
    , filtered : Array Catalog.Entry
    , slice : Logic.Slice
    , query : String
    , provider : String
    , providerOpen : Bool
    , providerFlip : Bool
    , providerSearch : String
    , vision : Bool
    , audio : Bool
    , layoutTabs : Ui.Tabs.Model Logic.Layout
    , themeButton : Logic.Theme
    , copy : Ui.CopyButton.Model
    , hoveredCap : Maybe String
    , bannerDismissed : Bool
    , viewport : Ports.Viewport
    }


type Msg
    = QueryChanged String
    | ClearQuery
    | ToggleProviderMenu
    | SelectProvider String
    | ProviderSearch String
    | ClearProviderSearch
    | CloseProviderMenu
    | ProviderFlip Bool
    | ToggleVision
    | ToggleAudio
    | LayoutTabsMsg (Ui.Tabs.Msg Logic.Layout)
    | ThemeSelected Logic.Theme
    | CopyMsg Ui.CopyButton.Msg
    | HoverCap (Maybe String)
    | DismissBanner
    | GotViewport Ports.Viewport
    | GotCatalog (Result Http.Error Catalog.LoadedCatalog)
    | NoOp


init : Flags -> ( Model, Cmd Msg )
init flags =
    let
        initialLayout =
            if flags.view == "card" then
                Logic.Grid

            else
                Logic.List

        model =
            { catalog = Catalog.Loading
            , filtered = Array.empty
            , slice = Logic.emptySlice
            , query = flags.search
            , provider = flags.provider
            , providerOpen = False
            , providerFlip = False
            , providerSearch = ""
            , vision = flags.vision
            , audio = flags.audio
            , layoutTabs =
                Ui.Tabs.init "layout-tabs"
                    (if initialLayout == Logic.Grid then
                        1

                     else
                        0
                    )
                    initialLayout
            , themeButton = Logic.themeFromFlag flags.theme
            , copy = Ui.CopyButton.init
            , hoveredCap = Nothing
            , bannerDismissed = False
            , viewport = { scrollY = 0, width = 1280, height = 900, catalogTop = 0 }
            }
    in
    ( model
    , Http.get
        { url = "/v3/providers"
        , expect = Http.expectJson GotCatalog Catalog.decoder
        }
    )


syncSlice : Model -> Model
syncSlice model =
    let
        next =
            Logic.visibleSlice
                model.layoutTabs.active
                model.viewport
                (Array.length model.filtered)
    in
    if next == model.slice then
        model

    else
        { model | slice = next }


refilter : Model -> Model
refilter model =
    let
        filtered =
            Logic.filter
                { query = model.query
                , provider = model.provider
                , vision = model.vision
                , audio = model.audio
                }
                (Catalog.entriesOf model.catalog)
    in
    syncSlice { model | filtered = filtered }


syncFiltersOf : Model -> Ports.SyncFilters
syncFiltersOf model =
    { provider = model.provider
    , search = model.query
    , vision = model.vision
    , audio = model.audio
    , card = model.layoutTabs.active == Logic.Grid
    }


update : Msg -> Model -> ( Model, Cmd Msg )
update msg model =
    case msg of
        QueryChanged query ->
            let
                next =
                    refilter { model | query = query }
            in
            ( next, Ports.syncFilters (syncFiltersOf next) )

        ClearQuery ->
            let
                next =
                    refilter { model | query = "" }
            in
            ( next, Ports.syncFilters (syncFiltersOf next) )

        ToggleProviderMenu ->
            let
                open =
                    not model.providerOpen
            in
            ( { model | providerOpen = open }
            , if open then
                Cmd.batch
                    [ Ui.Dropdown.measure ProviderFlip "provider-menu"
                    , Ui.Dropdown.focusSearch NoOp "provider-menu"
                    ]

              else
                Cmd.none
            )

        SelectProvider provider ->
            let
                next =
                    refilter
                        { model
                            | provider = provider
                            , providerOpen = False
                            , providerSearch = ""
                        }
            in
            ( next, Ports.syncFilters (syncFiltersOf next) )

        ProviderSearch query ->
            ( { model | providerSearch = query }, Cmd.none )

        ClearProviderSearch ->
            ( { model | providerSearch = "" }, Cmd.none )

        CloseProviderMenu ->
            ( { model | providerOpen = False }, Cmd.none )

        ProviderFlip flip ->
            ( { model | providerFlip = flip }, Cmd.none )

        ToggleVision ->
            let
                next =
                    refilter { model | vision = not model.vision }
            in
            ( next, Ports.syncFilters (syncFiltersOf next) )

        ToggleAudio ->
            let
                next =
                    refilter { model | audio = not model.audio }
            in
            ( next, Ports.syncFilters (syncFiltersOf next) )

        LayoutTabsMsg sub ->
            let
                ( tabs, cmd ) =
                    Ui.Tabs.update sub model.layoutTabs
            in
            if tabs.active /= model.layoutTabs.active then
                let
                    next =
                        syncSlice { model | layoutTabs = tabs }
                in
                ( next
                , Cmd.batch
                    [ Cmd.map LayoutTabsMsg cmd
                    , Ports.syncFilters (syncFiltersOf next)
                    ]
                )

            else
                ( syncSlice { model | layoutTabs = tabs }, Cmd.map LayoutTabsMsg cmd )

        ThemeSelected theme ->
            ( { model | themeButton = theme }
            , Ports.saveTheme (Logic.themeToString theme)
            )

        CopyMsg sub ->
            let
                ( copy, maybeText, cmd ) =
                    Ui.CopyButton.update sub model.copy
            in
            ( { model | copy = copy }
            , Cmd.batch
                [ Cmd.map CopyMsg cmd
                , maybeText
                    |> Maybe.map Ports.copyToClipboard
                    |> Maybe.withDefault Cmd.none
                ]
            )

        HoverCap key ->
            ( { model | hoveredCap = key }, Cmd.none )

        DismissBanner ->
            ( { model | bannerDismissed = True }, Cmd.none )

        GotViewport viewport ->
            ( syncSlice { model | viewport = viewport }, Cmd.none )

        GotCatalog result ->
            case result of
                Ok loaded ->
                    ( refilter { model | catalog = Catalog.Loaded loaded }, Cmd.none )

                Err _ ->
                    ( { model
                        | catalog = Catalog.Failed "Unable to load the catalog."
                        , filtered = Array.empty
                        , slice = Logic.emptySlice
                      }
                    , Cmd.none
                    )

        NoOp ->
            ( model, Cmd.none )


subscriptions : Model -> Sub Msg
subscriptions model =
    Sub.batch
        [ Sub.map LayoutTabsMsg (Ui.Tabs.subscriptions True model.layoutTabs)
        , Ui.Dropdown.subscriptions "provider-menu" model.providerOpen CloseProviderMenu
        , Ports.onViewport GotViewport
        ]


view : Model -> Html Msg
view model =
    View.Page.view
        { query = model.query
        , provider = model.provider
        , providerOpen = model.providerOpen
        , providerFlip = model.providerFlip
        , providerSearch = model.providerSearch
        , vision = model.vision
        , audio = model.audio
        , layoutTabs = model.layoutTabs
        , themeButton = model.themeButton
        , copy = model.copy
        , hoveredCap = model.hoveredCap
        , catalog = model.catalog
        , filtered = model.filtered
        , slice = model.slice
        , bannerDismissed = model.bannerDismissed
        , onQuery = QueryChanged
        , onClearQuery = ClearQuery
        , onToggleProvider = ToggleProviderMenu
        , onSelectProvider = SelectProvider
        , onProviderSearch = ProviderSearch
        , onClearProviderSearch = ClearProviderSearch
        , onToggleVision = ToggleVision
        , onToggleAudio = ToggleAudio
        , onLayoutTabs = LayoutTabsMsg
        , onThemeButton = ThemeSelected
        , onCopy = CopyMsg
        , onHoverCap = HoverCap
        , onDismissBanner = DismissBanner
        }
