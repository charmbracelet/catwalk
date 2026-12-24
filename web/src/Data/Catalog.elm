module Data.Catalog exposing
    ( Entry
    , LoadedCatalog
    , ProviderInfo
    , Remote(..)
    , decoder
    , entriesOf
    , providersOf
    )

import Array exposing (Array)
import Data.Model as Model
import Data.Provider as Provider exposing (Provider)
import Format
import Json.Decode as Decode exposing (Decoder)


type Remote
    = Loading
    | Failed String
    | Loaded LoadedCatalog


type alias ProviderInfo =
    { id : String
    , name : String
    }


type alias LoadedCatalog =
    { providers : List ProviderInfo
    , entries : Array Entry
    }


type alias Entry =
    { key : String
    , providerId : String
    , providerName : String
    , model : Model.Model
    , searchText : String
    }


decoder : Decoder LoadedCatalog
decoder =
    Decode.list Provider.decoder
        |> Decode.map fromProviders


fromProviders : List Provider -> LoadedCatalog
fromProviders providers =
    { providers = List.map (\p -> { id = p.id, name = p.name }) providers
    , entries =
        providers
            |> List.concatMap
                (\provider ->
                    List.map
                        (\model ->
                            { key = provider.id ++ "/" ++ model.id
                            , providerId = provider.id
                            , providerName = provider.name
                            , model = model
                            , searchText = buildSearchText provider model
                            }
                        )
                        provider.models
                )
            |> Array.fromList
    }


buildSearchText : Provider -> Model.Model -> String
buildSearchText provider model =
    let
        effort =
            model.reasoning.effortLevels
                |> List.concatMap (\level -> [ level.value, level.display ])
                |> String.join " "

        vision =
            if model.capabilities.vision then
                "vision"

            else
                ""

        audio =
            if model.capabilities.audio then
                "audio"

            else
                ""

        cacheCreate =
            model.pricing.cacheCreate
                |> Maybe.map Format.price
                |> Maybe.withDefault ""

        cacheHit =
            model.pricing.cacheHit
                |> Maybe.map Format.price
                |> Maybe.withDefault ""
    in
    [ model.name
    , model.id
    , provider.name
    , provider.id
    , Format.price model.pricing.input
    , Format.price model.pricing.output
    , cacheCreate
    , cacheHit
    , Format.tokens model.contextWindow
    , Format.thinking model.reasoning.thinking
    , effort
    , Maybe.withDefault "" model.reasoning.defaultEffortLevel
    , vision
    , audio
    ]
        |> String.join " "
        |> String.toLower


providersOf : Remote -> List ProviderInfo
providersOf remote =
    case remote of
        Loaded data ->
            data.providers

        Loading ->
            []

        Failed _ ->
            []


entriesOf : Remote -> Array Entry
entriesOf remote =
    case remote of
        Loaded data ->
            data.entries

        Loading ->
            Array.empty

        Failed _ ->
            Array.empty
