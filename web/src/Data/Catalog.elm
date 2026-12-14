module Data.Catalog exposing (Counts, Entry, Remote(..), counts, decoder, flatten, providersOf)

import Data.Model as Model
import Data.Provider as Provider exposing (Provider)
import Json.Decode as Decode exposing (Decoder)


type Remote
    = Loading
    | Failed String
    | Loaded (List Provider)


type alias Entry =
    { key : String
    , provider : Provider
    , model : Model.Model
    }


type alias Counts =
    { providers : Int
    , models : Int
    , vision : Int
    , reasoning : Int
    , audio : Int
    }


decoder : Decoder (List Provider)
decoder =
    Decode.list Provider.decoder


flatten : List Provider -> List Entry
flatten providers =
    providers
        |> List.concatMap
            (\provider ->
                List.map
                    (\model ->
                        { key = provider.id ++ "/" ++ model.id
                        , provider = provider
                        , model = model
                        }
                    )
                    provider.models
            )


providersOf : Remote -> List Provider
providersOf remote =
    case remote of
        Loaded providers ->
            providers

        Loading ->
            []

        Failed _ ->
            []


counts : List Provider -> Counts
counts providers =
    let
        entries =
            flatten providers
    in
    { providers = List.length providers
    , models = List.length entries
    , vision = List.length (List.filter (\entry -> entry.model.capabilities.vision) entries)
    , reasoning = List.length (List.filter (\entry -> Model.canReason entry.model) entries)
    , audio = List.length (List.filter (\entry -> entry.model.capabilities.audio) entries)
    }
