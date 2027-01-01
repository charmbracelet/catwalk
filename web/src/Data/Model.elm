module Data.Model exposing (Capabilities, EffortLevel, Model, Options, Pricing, Reasoning, Thinking(..), canReason, decoder)

import Dict exposing (Dict)
import Json.Decode as Decode exposing (Decoder)


andMap : Decoder a -> Decoder (a -> b) -> Decoder b
andMap =
    Decode.map2 (|>)


type Thinking
    = Always
    | Never
    | Toggleable
    | Unknown String


type alias Pricing =
    { input : Float
    , output : Float
    , cacheCreate : Maybe Float
    , cacheHit : Maybe Float
    }


type alias EffortLevel =
    { value : String
    , display : String
    }


type alias Reasoning =
    { thinking : Thinking
    , effortLevels : List EffortLevel
    , defaultEffortLevel : Maybe String
    }


type alias Capabilities =
    { vision : Bool
    , audio : Bool
    }


type alias Options =
    { temperature : Maybe Float
    , topP : Maybe Float
    , topK : Maybe Int
    , frequencyPenalty : Maybe Float
    , presencePenalty : Maybe Float
    , providerOptions : Dict String Decode.Value
    }


type alias Model =
    { id : String
    , name : String
    , type_ : Maybe String
    , pricing : Pricing
    , contextWindow : Int
    , defaultMaxTokens : Int
    , reasoning : Reasoning
    , capabilities : Capabilities
    , maxAttachments : Maybe Int
    , options : Options
    }


canReason : Model -> Bool
canReason model =
    case model.reasoning.thinking of
        Never ->
            False

        Unknown "" ->
            False

        _ ->
            True


decoder : Decoder Model
decoder =
    Decode.succeed Model
        |> andMap (Decode.field "id" Decode.string)
        |> andMap (Decode.field "name" Decode.string)
        |> andMap (Decode.maybe (Decode.field "type" Decode.string))
        |> andMap (Decode.field "pricing" pricingDecoder)
        |> andMap (Decode.field "context_window" intDecoder)
        |> andMap (Decode.field "default_max_tokens" intDecoder)
        |> andMap (Decode.oneOf [ Decode.field "reasoning" reasoningDecoder, Decode.succeed emptyReasoning ])
        |> andMap (Decode.oneOf [ Decode.field "capabilities" capabilitiesDecoder, Decode.succeed emptyCapabilities ])
        |> andMap (Decode.maybe (Decode.field "max_attachments" Decode.int))
        |> andMap (Decode.oneOf [ Decode.field "options" optionsDecoder, Decode.succeed emptyOptions ])


optionsDecoder : Decoder Options
optionsDecoder =
    Decode.succeed Options
        |> andMap (Decode.maybe (Decode.field "temperature" Decode.float))
        |> andMap (Decode.maybe (Decode.field "top_p" Decode.float))
        |> andMap (Decode.maybe (Decode.field "top_k" Decode.int))
        |> andMap (Decode.maybe (Decode.field "frequency_penalty" Decode.float))
        |> andMap (Decode.maybe (Decode.field "presence_penalty" Decode.float))
        |> andMap
            (Decode.maybe (Decode.field "provider_options" (Decode.dict Decode.value))
                |> Decode.map (Maybe.withDefault Dict.empty)
            )


emptyOptions : Options
emptyOptions =
    { temperature = Nothing
    , topP = Nothing
    , topK = Nothing
    , frequencyPenalty = Nothing
    , presencePenalty = Nothing
    , providerOptions = Dict.empty
    }


pricingDecoder : Decoder Pricing
pricingDecoder =
    Decode.succeed Pricing
        |> andMap (Decode.field "input" Decode.float)
        |> andMap (Decode.field "output" Decode.float)
        |> andMap (optionalPositiveFloat "cache_create")
        |> andMap (optionalPositiveFloat "cache_hit")


optionalPositiveFloat : String -> Decoder (Maybe Float)
optionalPositiveFloat field =
    Decode.maybe (Decode.field field Decode.float)
        |> Decode.map
            (\value ->
                case value of
                    Just n ->
                        if n == 0 then
                            Nothing

                        else
                            Just n

                    Nothing ->
                        Nothing
            )


reasoningDecoder : Decoder Reasoning
reasoningDecoder =
    Decode.succeed Reasoning
        |> andMap (Decode.field "thinking" thinkingDecoder)
        |> andMap
            (Decode.maybe (Decode.field "effort_levels" (Decode.list effortDecoder))
                |> Decode.map (Maybe.withDefault [])
            )
        |> andMap (Decode.maybe (Decode.field "default_effort_level" Decode.string))


effortDecoder : Decoder EffortLevel
effortDecoder =
    Decode.map2 EffortLevel
        (Decode.field "value" Decode.string)
        (Decode.oneOf [ Decode.field "display" Decode.string, Decode.field "value" Decode.string ])


thinkingDecoder : Decoder Thinking
thinkingDecoder =
    Decode.string
        |> Decode.map
            (\value ->
                case value of
                    "always" ->
                        Always

                    "never" ->
                        Never

                    "toggleable" ->
                        Toggleable

                    other ->
                        Unknown other
            )


capabilitiesDecoder : Decoder Capabilities
capabilitiesDecoder =
    Decode.map2 Capabilities
        (Decode.oneOf [ Decode.field "vision" Decode.bool, Decode.succeed False ])
        (Decode.oneOf [ Decode.field "audio" Decode.bool, Decode.succeed False ])


emptyReasoning : Reasoning
emptyReasoning =
    { thinking = Never
    , effortLevels = []
    , defaultEffortLevel = Nothing
    }


emptyCapabilities : Capabilities
emptyCapabilities =
    { vision = False
    , audio = False
    }


intDecoder : Decoder Int
intDecoder =
    Decode.oneOf
        [ Decode.int
        , Decode.float |> Decode.map round
        ]
