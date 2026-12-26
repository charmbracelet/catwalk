module Data.Provider exposing (Provider, decoder, logoSlug)

import Data.Model as Model
import Dict exposing (Dict)
import Json.Decode as Decode exposing (Decoder)


andMap : Decoder a -> Decoder (a -> b) -> Decoder b
andMap =
    Decode.map2 (|>)


type alias Provider =
    { name : String
    , id : String
    , type_ : String
    , apiEndpoint : Maybe String
    , defaultLargeModelId : Maybe String
    , defaultSmallModelId : Maybe String
    , defaultHeaders : Dict String String
    , sessionAffinityHeader : Maybe String
    , requestEncoding : Maybe String
    , models : List Model.Model
    }


decoder : Decoder Provider
decoder =
    Decode.succeed Provider
        |> andMap (Decode.field "name" Decode.string)
        |> andMap (Decode.field "id" Decode.string)
        |> andMap (Decode.oneOf [ Decode.field "type" Decode.string, Decode.succeed "" ])
        |> andMap (Decode.maybe (Decode.field "api_endpoint" Decode.string))
        |> andMap (Decode.maybe (Decode.field "default_large_model_id" Decode.string))
        |> andMap (Decode.maybe (Decode.field "default_small_model_id" Decode.string))
        |> andMap
            (Decode.maybe (Decode.field "default_headers" (Decode.dict Decode.string))
                |> Decode.map (Maybe.withDefault Dict.empty)
            )
        |> andMap (Decode.maybe (Decode.field "session_affinity_header" Decode.string))
        |> andMap (Decode.maybe (Decode.field "request_encoding" Decode.string))
        |> andMap
            (Decode.maybe (Decode.field "models" (Decode.list Model.decoder))
                |> Decode.map (Maybe.withDefault [])
            )


logoSlug : String -> String
logoSlug id =
    case id of
        "hyper" ->
            "charm"

        "gemini" ->
            "google"

        "bedrock-europe" ->
            "bedrock"

        "bedrock-united-states" ->
            "bedrock"

        "zhipu-coding" ->
            "zhipu"

        "kimi-coding" ->
            "kimi"

        "copilot" ->
            "githubcopilot"

        "qiniucloud" ->
            "qiniu"

        "opencode-zen" ->
            "opencode"

        "opencode-go" ->
            "opencode"

        "alibaba-singapore" ->
            "alibabacloud"

        "alibaba-united-states" ->
            "alibaba"

        "alibaba-us" ->
            "alibabacloud"

        "qwencloud-token-plan" ->
            "qwen"

        "qwencloud-payg-singapore" ->
            "qwen"

        "qwencloud-payg-virginia" ->
            "qwen"

        "qianwen-token-plan" ->
            "qwen"

        "qianwen-payg-beijing" ->
            "qwen"

        "minimax-china" ->
            "minimax"

        "amd-tokenlab" ->
            "amd"

        _ ->
            id
