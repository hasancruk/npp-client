package main

import (
	_ "context"
	"fmt"
	"log"
	"net/http"
	"npp-client/components"
	"strings"

	_ "github.com/aws/aws-sdk-go-v2/config"
	_ "github.com/aws/aws-sdk-go-v2/credentials"
	_ "github.com/aws/aws-sdk-go-v2/service/bedrock"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

const port = 5678
const region = "eu-west-2"
// const interactWithBedrockAgent = async (query: string) => {
//     const { BedrockAgentRuntimeClient, InvokeAgentCommand } = await import('@aws-sdk/client-bedrock-agent-runtime');
//     try {
//         const client = new BedrockAgentRuntimeClient({
//           region: 'eu-west-2',
//           credentials: {
//             accessKeyId:  '',
//             secretAccessKey: '',
//             sessionToken:  '',      },
//          });
//     const sessionId = "JC2";
//       const command = new InvokeAgentCommand({
//         agentId: 'VMLS4CTGU4',
//         agentAliasId: 'DQVPUYHZDQ',
//         sessionId: sessionId,
//         inputText: query,
//       });

//       const response = await client.send(command);

//       if (!response.completion) {
//         throw new Error("Completion is undefined");
//       }

//       let completion = "";

//       for await (const chunkEvent of response.completion) {
//         const chunk = chunkEvent.chunk;
//         if (chunk && chunk.bytes) {
//           const decodedResponse = new TextDecoder("utf-8").decode(chunk.bytes);
//           completion += decodedResponse;
//         }
//       }

//       return completion.trim();
//     } catch (error) {
//       console.error("Error interacting with Bedrock Agent:", error);
//       throw new Error("Failed to interact with Bedrock Agent");
//     }
//   };

func main() {
	// ctx := context.Background()
	// sdkConfig, err := config.LoadDefaultConfig(
	// 	ctx,
	// 	config.WithRegion(region),
	// 	config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
	// 		"", // Access Key ID
 //    	"", // Secret Access Key
 //      "",  // Session Token
	// 	))
	// )
	// if err != nil {
	// 	fmt.Println("Couldn't load default configuration. Have you set up your AWS account?")
	// 	fmt.Println(err)
	// 	return
	// }
	// bedrockClient := bedrock.NewFromConfig(sdkConfig)
	// modelInput := 

	// Frontend

	r := chi.NewRouter()

	filesDir := http.Dir("./static")
	FileServer(r, "/static", filesDir)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		home := components.Index()
		home.Render(r.Context(), w)
	})

	r.Post("/search", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			fmt.Println("Form could not be parsed")
		}

		userInput := r.Form.Get("prompt")

		sse := datastar.NewSSE(w, r)

		output := components.Output(userInput)

		if err := sse.PatchElementTempl(output, datastar.WithModeAppend(), datastar.WithSelectorID("hope-output")); err != nil {
			return
		}
	})	
	// r.Get("/hello-world", func(w http.ResponseWriter, r *http.Request) {
	// 	store := &Store{}
	// 	if err := datastar.ReadSignals(r, store); err != nil {
	// 		http.Error(w, err.Error(), http.StatusBadRequest)
	// 		return
	// 	}

	// 	sse := datastar.NewSSE(w, r)

	// 	for i := 0; i < len(message); i++ {
	// 		if err := sse.PatchElements(`<div id="message">` + message[:i+1] + `</div>`); err != nil {
	// 			return
	// 		}
	// 		time.Sleep(store.Delay * time.Millisecond)
	// 	}
	// })

	log.Printf("Starting server on http://localhost:%d", port)

	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), r); err != nil {
		panic(err)
	}
}

// FileServer conveniently sets up a http.FileServer handler to serve
// static files from a http.FileSystem.
func FileServer(r chi.Router, path string, root http.FileSystem) {
	if strings.ContainsAny(path, "{}*") {
		panic("FileServer does not permit any URL parameters.")
	}

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", 301).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}
